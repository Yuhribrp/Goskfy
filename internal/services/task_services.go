package services

import "github.com/Yuhribrp/goskfy/internal/store"

type TaskServices struct {
	Store store.TaskStore
}

func NewTaskServices(store store.TaskStore) *TaskServices {
	return &TaskServices{
		Store: store,
	}
}

func (s *TaskServices) CreateTask(title, description string, priority int32) (store.Task, error) {
	// validation logic can be added here
	// business logic can be added here

	task, err := s.Store.CreateTask(title, description, priority)
	if err != nil {
		return store.Task{}, err
	}
	return task, nil
}

func (s *TaskServices) GetTask(id int32) (store.Task, error) {
	// validation logic can be added here
	// business logic can be added here

	task, err := s.Store.GetTaskById(id)
	if err != nil {
		return store.Task{}, err
	}
	return task, nil
}

func (s *TaskServices) ListTasks() ([]store.Task, error) {
	// validation logic can be added here
	// business logic can be added here

	tasks, err := s.Store.ListTasks()
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *TaskServices) UpdateTask(
	id int32,
	title, description string,
	priority int32,
) (store.Task, error) {
	// validation logic can be added here
	// business logic can be added here

	task, err := s.Store.UpdateTask(id, title, description, priority)
	if err != nil {
		return store.Task{}, err
	}
	return task, nil
}

func (s *TaskServices) DeleteTask(id int32) error {
	// validation logic can be added here
	// business logic can be added here

	return s.Store.DeleteTask(id)
}
