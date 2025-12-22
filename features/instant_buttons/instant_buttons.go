package instant_buttons

import (
    "fmt"
    "strings"
	"net/http"
	"gorm.io/gorm"
)

func GetHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file_name :=strings.Join(strings.Split(r.URL.Path, "/")[2:], "/")
		fmt.Println("fetching...",file_name)
		http.ServeFile(w, r, file_name)
		fmt.Println("file sent !")
	}
}