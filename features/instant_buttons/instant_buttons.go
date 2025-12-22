package instant_buttons

import (
    "fmt"
    "strings"
	"net/http"
	"gorm.io/gorm"
	"os"
)

func GetHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file_name :=strings.Join(strings.Split(r.URL.Path, "/")[2:], "/")
		fmt.Println("fetching...",file_name)
		pwd, err := os.Getwd()
    	if err != nil {
    	    fmt.Println(err)
    	    os.Exit(1)
    	}
		fmt.Println(pwd+"/../../features/instant_buttons/"+file_name)
		http.ServeFile(w, r, pwd+"/../../features/instant_buttons/"+file_name)
		fmt.Println("file sent !")
	}
}