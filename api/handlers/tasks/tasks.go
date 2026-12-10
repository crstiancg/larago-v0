package tasks

import (
	"net/url"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

var (
	postType    = model.MorphName[models.Post]()
	productType = model.MorphName[models.Product]()
)

type Filters struct {
	Search   string              `json:"search"`
	Status   models.TaskStatus   `json:"status"`
	Priority models.TaskPriority `json:"priority"`
	Type     string              `json:"type"`
	Mine     bool                `json:"mine"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.TaskPending, models.TaskInProgress, models.TaskDone)),
		rule.Field(&f.Priority, rule.In(models.TaskLow, models.TaskMedium, models.TaskHigh)),
		rule.Field(&f.Type, rule.In(postType, productType)),
	)
}

type Prefill struct {
	TaskableType string `json:"taskable_type"`
	TaskableID   int64  `json:"taskable_id"`
}

type Option struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type PostOption struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type TaskForm struct {
	UserID       *int64              `json:"user_id"`
	TaskableType string              `json:"taskable_type"`
	TaskableID   int64               `json:"taskable_id"`
	Title        string              `json:"title"`
	Description  *string             `json:"description"`
	Status       models.TaskStatus   `json:"status"`
	Priority     models.TaskPriority `json:"priority"`
	DueDate      *date.Date          `json:"due_date"`
}

func (f *TaskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, model.Exists[models.User]()),
		rule.Field(&f.TaskableType, rule.Required, rule.In(postType, productType)),
		rule.Field(&f.TaskableID, rule.Required,
			rule.When(f.TaskableType == postType, model.Exists[models.Post]()),
			rule.When(f.TaskableType == productType, model.Exists[models.Product]()),
		),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Status, rule.In(models.TaskPending, models.TaskInProgress, models.TaskDone)),
		rule.Field(&f.Priority, rule.In(models.TaskLow, models.TaskMedium, models.TaskHigh)),
	)
}

func (f *TaskForm) status() models.TaskStatus {
	if f.Status == "" {
		return models.TaskPending
	}

	return f.Status
}

func (f *TaskForm) priority() models.TaskPriority {
	if f.Priority == "" {
		return models.TaskMedium
	}

	return f.Priority
}

func (f *TaskForm) task() models.Task {
	return models.Task{
		UserID:       f.UserID,
		TaskableType: f.TaskableType,
		TaskableID:   f.TaskableID,
		Title:        f.Title,
		Description:  f.Description,
		Status:       f.status(),
		Priority:     f.priority(),
		DueDate:      f.DueDate,
	}
}

func (f *TaskForm) values() db.Values {
	return db.Values{
		"user_id":       f.UserID,
		"taskable_type": f.TaskableType,
		"taskable_id":   f.TaskableID,
		"title":         f.Title,
		"description":   f.Description,
		"status":        f.status(),
		"priority":      f.priority(),
		"due_date":      f.DueDate,
	}
}

func formOptions(r *web.Request) (inertia.Props, error) {
	users, err := db.Table("users").Select("id", "name").OrderBy("name").Get[Option](r)
	if err != nil {
		return nil, err
	}

	posts, err := db.Table("posts").Select("id", "title").OrderBy("title").Get[PostOption](r)
	if err != nil {
		return nil, err
	}

	products, err := db.Table("products").Select("id", "name").OrderBy("name").Get[Option](r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"users": users, "posts": posts, "products": products}, nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	tasks, err := model.Query[models.Task]().
		With("assignee", "taskable").
		When(filters.Status != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Priority != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("priority", filters.Priority)
		}).
		When(filters.Type != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("taskable_type", filters.Type)
		}).
		When(filters.Mine, func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereEq("user_id", models.CurrentUser(r).ID)
		}).
		When(filters.Search != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereLike("title", support.Contains(filters.Search), false)
		}).
		Latest("id").
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	appends := url.Values{
		"search":   {filters.Search},
		"status":   {string(filters.Status)},
		"priority": {string(filters.Priority)},
		"type":     {filters.Type},
	}
	if filters.Mine {
		appends.Set("mine", "1")
	}
	tasks = tasks.Appends(appends)

	return inertia.Render("Tasks/Index", inertia.Props{"tasks": tasks, "filters": filters})
}

func Create(r *web.Request) *web.Response {
	prefill, err := r.Query[Prefill]()
	if err != nil {
		return web.Fail(err)
	}

	props, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	props["prefill"] = prefill

	return inertia.Render("Tasks/Create", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TaskForm]()
	if err != nil {
		return web.Fail(err)
	}

	task := form.task()
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task created.")

	return web.RedirectRoute("tasks.index")
}

func Show(r *web.Request) *web.Response {
	task, err := model.Query[models.Task]().
		With("assignee", "taskable").
		FromRoute(r, "task")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Show", inertia.Props{"task": task})
}

func Edit(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	props, err := formOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	props["task"] = task

	return inertia.Render("Tasks/Edit", props)
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TaskForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, form.values()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task updated.")

	return web.RedirectRoute("tasks.show", "task", &task)
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task deleted.")

	return web.RedirectRoute("tasks.index")
}
