package models

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func OpenDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("не вдалося підключитися до бази даних: %w", err)
	}
	return db, nil
}

type App struct {
	Categories        *CategoryRepository
	Elements          *ElementRepository
	Parameters        *ParametersRepository
	ElementParameters *ElementParametersRepository
	Users             *UserRepository
}

func NewApp(db *sql.DB) *App {
	return &App{
		Categories:        NewCategoryRepository(db),
		Elements:          NewElementRepository(db),
		Parameters:        NewParametersRepository(db),
		ElementParameters: NewElementParametersRepository(db),
		Users:             NewUserRepository(db),
	}
}

func (a *App) DeleteElement(id int) (found bool, err error) {
	return a.Elements.DeleteByID(id)
}

func (a *App) DeleteParameter(id int) (found bool, err error) {
	return a.Parameters.DeleteByID(id)
}

func (a *App) ElementView(id int) (view ElementView, ok bool) {
	e := a.Elements.Get(id)
	if e == nil {
		return ElementView{}, false
	}
	return e.ToArray(a.Categories), true
}

func (a *App) ElementViews() []ElementView {
	all := a.Elements.All()
	views := make([]ElementView, 0, len(all))
	for _, e := range all {
		views = append(views, e.ToArray(a.Categories))
	}
	return views
}

func (a *App) ParametersView(id int) (view ParametersView, ok bool) {
	p := a.Parameters.Get(id)
	if p == nil {
		return ParametersView{}, false
	}
	return p.ToArray(), true
}

func (a *App) ParametersViews() []ParametersView {
	all := a.Parameters.All()
	views := make([]ParametersView, 0, len(all))
	for _, p := range all {
		views = append(views, p.ToArray())
	}
	return views
}

func (a *App) ElementParametersView(id int) (view ElementParametersView, ok bool) {
	ep := a.ElementParameters.Get(id)
	if ep == nil {
		return ElementParametersView{}, false
	}
	return ep.ToArray(), true
}

func (a *App) ElementParametersViews() []ElementParametersView {
	all := a.ElementParameters.All()
	views := make([]ElementParametersView, 0, len(all))
	for _, ep := range all {
		views = append(views, ep.ToArray())
	}
	return views
}

func (a *App) CategoryViews() []CategoryView {
	all := a.Categories.All()
	views := make([]CategoryView, 0, len(all))
	for _, c := range all {
		views = append(views, c.ToArray())
	}
	return views
}

func (a *App) SearchElementViews(query string) []ElementView {
	found := a.Elements.Search(query)
	views := make([]ElementView, 0, len(found))
	for _, e := range found {
		views = append(views, e.ToArray(a.Categories))
	}
	return views
}

func (a *App) SearchParametersViews(query string) []ParametersView {
	found := a.Parameters.Search(query)
	views := make([]ParametersView, 0, len(found))
	for _, p := range found {
		views = append(views, p.ToArray())
	}
	return views
}

func (a *App) SearchElementParametersViews(query string) []ElementParametersView {
	found := a.ElementParameters.Search(query)
	views := make([]ElementParametersView, 0, len(found))
	for _, ep := range found {
		views = append(views, ep.ToArray())
	}
	return views
}

func (a *App) SearchCategoryViews(query string) []CategoryView {
	found := a.Categories.Search(query)
	views := make([]CategoryView, 0, len(found))
	for _, c := range found {
		views = append(views, c.ToArray())
	}
	return views
}
