package todo

import (
	"maps"
	"sync"
)

type TaskList struct {
	tasks map[string]Task
	mtx   sync.RWMutex
}

func NewList() *TaskList {
	return &TaskList{
		tasks: make(map[string]Task),
	}
}

func (list *TaskList) AddTask(task Task) error {
	defer list.mtx.RUnlock()
	list.mtx.RLock()
	if _, ok := list.tasks[task.Title]; ok {
		return ErrTaskAlreadyExists
	}

	list.tasks[task.Title] = task

	return nil
}

func (list *TaskList) GetTask(title string) (Task, error) {
	defer list.mtx.RUnlock()
	list.mtx.RLock()
	task, ok := list.tasks[title]

	if !ok {
		return Task{}, ErrTaskNotFound
	}

	return task, nil
}

func (list *TaskList) ListTasks() map[string]Task {
	tempList := make(map[string]Task, len(list.tasks))
	maps.Copy(tempList, list.tasks)

	return tempList
}

func (list *TaskList) ListNotCompletedTasks() map[string]Task {
	defer list.mtx.RUnlock()
	list.mtx.RLock()
	tmpList := make(map[string]Task)
	for k, v := range list.tasks {
		if !v.Completed {
			tmpList[k] = v
		}
	}

	return tmpList
}

func (list *TaskList) CompleteTask(title string) (*Task, error) {
	defer list.mtx.Unlock()
	list.mtx.Lock()
	task, ok := list.tasks[title]

	if !ok {
		return nil, ErrTaskNotFound
	}

	task.Complete()

	list.tasks[title] = task

	return &task, nil
}

func (list *TaskList) UncompleteTask(title string) (*Task, error) {
	defer list.mtx.Unlock()
	list.mtx.Lock()
	task, ok := list.tasks[title]

	if !ok {
		return nil, ErrTaskNotFound
	}

	task.Uncomplete()

	list.tasks[title] = task

	return &task, nil
}

func (list *TaskList) DeleteTask(title string) (*Task, error) {
	defer list.mtx.Unlock()
	list.mtx.Lock()
	task, ok := list.tasks[title]

	if !ok {
		return nil, ErrTaskNotFound
	}

	delete(list.tasks, title)

	return &task, nil
}
