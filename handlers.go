package main

import (
    "encoding/json"
    "net/http"
    "strconv"
)

// 📌 إضافة مستخدم جديد
func AddUserHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "❌ Only POST allowed", http.StatusMethodNotAllowed)
        return
    }

    var data struct {
        Phone       string `json:"phone"`
        NameCompany string `json:"name_company"`
        Password    string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    err := AddUser(db, data.Phone, data.NameCompany, data.Password)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    w.Write([]byte("✅ تم إضافة المستخدم بنجاح"))
}

// 📌 تسجيل الدخول
func LoginHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "❌ Only POST allowed", http.StatusMethodNotAllowed)
        return
    }

    var data struct {
        Phone    string `json:"phone"`
        Password string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    if LoginUser(db, data.Phone, data.Password) {
        w.Write([]byte("✅ تسجيل الدخول ناجح"))
    } else {
        http.Error(w, "❌ فشل تسجيل الدخول", 401)
    }
}

// 📌 حذف مستخدم
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
    phone := r.URL.Query().Get("phone")
    if phone == "" {
        http.Error(w, "رقم الجوال مفقود", 400)
        return
    }

    err := DeleteUser(db, phone)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    w.Write([]byte("🗑️ تم حذف المستخدم بنجاح"))
}

// 📌 إضافة منتج
func AddProductHandler(w http.ResponseWriter, r *http.Request) {
    var data struct {
        CompanyID int    `json:"company_id"`
        Name      string `json:"name_product"`
        Poirse    int    `json:"poirse"`
        Points    int    `json:"points"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    err := AddProduct(db, data.CompanyID, data.Name, data.Poirse, data.Points)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    w.Write([]byte("✅ تم إضافة المنتج بنجاح"))
}

// 📌 تحديث منتج
func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
    var data struct {
        ID      int    `json:"id"`
        Name    string `json:"name_product"`
        Poirse  int    `json:"poirse"`
        Points  int    `json:"points"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    err := UpdateProduct(db, data.ID, data.Name, data.Poirse, data.Points)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    w.Write([]byte("✏️ تم تعديل المنتج بنجاح"))
}

// 📌 جلب المنتجات حسب الشركة
func GetProductsHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Query().Get("company_id")
    id, _ := strconv.Atoi(idStr)

    products, err := GetProductsByCompany(db, id)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    json.NewEncoder(w).Encode(products)
}

// 📌 إضافة أو إنشاء نقاط
func AddOrCreatePointsHandler(w http.ResponseWriter, r *http.Request) {
    var data struct {
        Phone      string `json:"phone"`
        PointsToAdd int   `json:"points"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    err := AddOrCreatePoints(db, data.Phone, data.PointsToAdd)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    w.Write([]byte("✅ تم إضافة/إنشاء النقاط بنجاح"))
}

// 📌 تعديل النقاط (جمع أو طرح)
func UpdatePointsHandler(w http.ResponseWriter, r *http.Request) {
    var data struct {
        Phone  string `json:"phone"`
        Change int    `json:"change"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    err := UpdatePoints(db, data.Phone, data.Change)
    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    w.Write([]byte("✅ تم تعديل النقاط بنجاح"))
}
