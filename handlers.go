package main

import (
	"BlogBackend/business"
	"BlogBackend/loggers"
	"net/http"
)

var logger = loggers.InitialzeLogger("businessLogger")

func HandleMeta(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	data, err := business.GetMetaData()
	if err != nil {
		logger.Error("Error Gettting the metadata", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	_, err = w.Write(data)
	if err != nil {
		logger.Error("HANDLE META: Error in Writing data", "error", err)
		return
	}
}

func HandlePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	data, err := business.GenerateHTML(r.PathValue("slug"))
	if err != nil {
		logger.Error("Error Getting the Post data", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	_, err = w.Write(data)
	if err != nil {
		logger.Error("HANDLE POST: Error in Writing data", "error", err)
		return
	}
}
