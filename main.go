package main

import (
    "database/sql"
    "log"
    "net/http"
"os"
    _ "github.com/lib/pq"
)

var db *sql.DB

func main() {
    var err error
    connStr := "postgres://koyeb-adm:npg_b5XZ7aLsBIDm@ep-bold-bonus-a2bi1k94.eu-central-1.pg.koyeb.app/koyebdb"
    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("خطأ في الاتصال بقاعدة البيانات:", err)
    }

    http.HandleFunc("/add-user", withCORS(AddUserHandler))
    http.HandleFunc("/login", withCORS(LoginHandler))
    http.HandleFunc("/delete-user", withCORS(DeleteUserHandler))

    http.HandleFunc("/add-product", withCORS(AddProductHandler))
    http.HandleFunc("/update-product", withCORS(UpdateProductHandler))
    http.HandleFunc("/get-products", withCORS(GetProductsHandler))

    http.HandleFunc("/add-or-create-points", withCORS(AddOrCreatePointsHandler))
    http.HandleFunc("/update-points", withCORS(UpdatePointsHandler))

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    log.Fatal(http.ListenAndServe(":"+port, nil))
    
}

func withCORS(h http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        h(w, r)
    }
}