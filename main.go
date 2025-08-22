package main


import (
    "fmt"
    "html/template"
    "log"
    "net/http"
)


type PaymentForm struct {
    GroceryItems []string
    PaymentMethod string
}


func indexHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        tmpl, err := template.ParseFiles("index.html")
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        tmpl.Execute(w, nil)
    } else if r.Method == http.MethodPost {
        err := r.ParseForm()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        groceryItems := r.Form["grocery-item"]
        paymentMethod := r.Form.Get("payment-method")
        if len(groceryItems) == 0 || paymentMethod == "" {
            http.Error(w, "Please select grocery items and payment method", http.StatusBadRequest)
            return
        }
        paymentForm := PaymentForm{GroceryItems: groceryItems, PaymentMethod: paymentMethod}
        tmpl, err := template.ParseFiles("result.html")
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        tmpl.Execute(w, paymentForm)
    }
}


func main() {
    http.HandleFunc("/", indexHandler)
    http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
    fmt.Println("Server is listening on port 8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}