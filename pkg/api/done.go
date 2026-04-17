package api

import (
	"encoding/json"
	"final/pkg/db"
	"net/http"
	"time"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

// doneTaskHandler обрабатывает запросы к api/done
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
		err := ErrorResponse{Error: "метод не разрешен"}
		//w.WriteHeader(http.StatusMethodNotAllowed)
		//json.NewEncoder(w).Encode(err)
		writeJson (w,err,http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		err := ErrorResponse{Error: "не задан id"}
		//w.WriteHeader(http.StatusBadRequest)
		//json.NewEncoder(w).Encode(err)
		writeJson (w,err,http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		err := ErrorResponse{Error: "задача не найдена"}
		//w.WriteHeader(http.StatusOK)
		//json.NewEncoder(w).Encode(err)
		writeJson (w,err,http.StatusOK)
		return
	}

	if task.Repeat == "" {
		// Удаляем задачу, если нет  повторений
		err = db.DeleteTask(id)
		if err != nil {
			err := ErrorResponse{Error: "не удалось удалить задачу"}
			//w.WriteHeader(http.StatusInternalServerError)
			//json.NewEncoder(w).Encode(err)
			writeJson (w,err,http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(struct{}{}) // Возвращаем пустой JSON (OK)
		return
	}

	// Если задача периодическая - рассчитываем следующую дату
	nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		jsonErr := ErrorResponse{Error: "ошибка при расчёте следующей даты"}
		//w.WriteHeader(http.StatusInternalServerError)
		//json.NewEncoder(w).Encode(jsonErr)
		writeJson (w,jsonErr,http.StatusInternalServerError)
		return
	}
	// Обновляем дату у задания в базе данных
	err = db.UpdateDate(nextDate, id)
	if err != nil {
		err := ErrorResponse{Error: "не удалось установить следующую дату посторения"}
		//w.WriteHeader(http.StatusInternalServerError)
		//json.NewEncoder(w).Encode(err)
		writeJson (w,err,http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(struct{}{}) // Возвращаем пустой JSON (OK)

}
