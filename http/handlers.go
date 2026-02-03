package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"todo/todo"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.TaskList
}

func NewHTTPHandlers(todoList *todo.TaskList) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: todoList,
	}
}

func (h *HTTPHandlers) WriteError(w http.ResponseWriter, err error, status int) {
	errDTO := ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}

	http.Error(w, errDTO.ToString(), status)
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	var taskDTO TaskDTO

	if err := json.NewDecoder(r.Body).Decode(&taskDTO); err != nil {
		h.WriteError(w, err, http.StatusBadRequest)
		return
	}

	if err := taskDTO.ValidateForCreate(); err != nil {
		h.WriteError(w, err, http.StatusBadRequest)
		return
	}

	taskTodo := todo.NewTask(taskDTO.Title, taskDTO.Description)

	if err := h.todoList.AddTask(taskTodo); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrTaskAlreadyExists) {
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.MarshalIndent(taskTodo, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println(err)
	}

}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	task, err := h.todoList.GetTask(title)

	if err != nil {
		errorDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errorDto.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errorDto.ToString(), http.StatusInternalServerError)
		}

		return
	}
	b, err := json.MarshalIndent(task, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println(err)
		return
	}

}

func (h *HTTPHandlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	b, err := json.MarshalIndent(h.todoList.ListTasks(), "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println(err)
		return
	}
}

func (h *HTTPHandlers) HandleGetAllUnCompletedTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.todoList.ListNotCompletedTasks()

	b, err := json.MarshalIndent(tasks, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println(err)
		return
	}

}

func (h *HTTPHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {
	var completeTDO CompleteTaskTDO

	if err := json.NewDecoder(r.Body).Decode(&completeTDO); err != nil {
		h.WriteError(w, err, http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	if completeTDO.complete {
		if _, err := h.todoList.CompleteTask(title); err != nil {
			errorDto := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}

			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errorDto.ToString(), http.StatusNotFound)
			} else {
				http.Error(w, errorDto.ToString(), http.StatusInternalServerError)
			}
		}
	} else {
		if _, err := h.todoList.UncompleteTask(title); err != nil {
			errorDto := ErrorDTO{
				Message: err.Error(),
				Time:    time.Now(),
			}

			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errorDto.ToString(), http.StatusNotFound)
			} else {
				http.Error(w, errorDto.ToString(), http.StatusInternalServerError)
			}
		}
	}

	task, _ := h.todoList.CompleteTask(title)

	b, err := json.MarshalIndent(task, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println(err)
		return
	}
}

func (h *HTTPHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	task, err := h.todoList.DeleteTask(title)
	if err != nil {
		errorDto := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errorDto.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errorDto.ToString(), http.StatusInternalServerError)
		}
	}

	b, err := json.MarshalIndent(task, "", "	")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println(err)
		return
	}
}
