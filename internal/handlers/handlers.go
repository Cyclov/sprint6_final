package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandleMain(res http.ResponseWriter, req *http.Request) {

	http.ServeFile(res, req, "./index.html")
}

func HandleUpload(res http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodPost {
		http.Error(res, "Поддерживается только метод Post", http.StatusInternalServerError)
		return
	}

	err := req.ParseMultipartForm(10 << 20)

	if err != nil {
		http.Error(res, "Ошибка при получении файла с формы", http.StatusInternalServerError)
		return
	}

	file, hendler, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "Ошибка при загрузке файла", http.StatusInternalServerError)
		return
	}

	defer file.Close()

	dataByte, err := io.ReadAll(file)

	if err != nil {
		http.Error(res, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	convertedStr := service.ConvertStr(string(dataByte))

	ext := filepath.Ext(hendler.Filename)

	if ext == "" {
		ext = ".txt"
	}

	fileName := time.Now().UTC().Format("20060102_150405") + ext

	newFile, err := os.Create(fileName)

	if err != nil {
		http.Error(res, "Ошибка создания файла с ответом", http.StatusInternalServerError)
		return
	}

	defer newFile.Close()
	_, err = newFile.WriteString(convertedStr)

	if err != nil {
		http.Error(res, "Ошибка записи в файл ответа", http.StatusInternalServerError)
		return
	}

	res.Header().Set("content-type", "text/plain; charset=utf-8")
	res.WriteHeader(http.StatusOK)

	_, err = res.Write([]byte(convertedStr))

	if err != nil {
		log.Fatal("Не удалось отправить ответ сервера :", err)
		return
	}

}
