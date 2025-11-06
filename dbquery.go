package main
import(
	"database/sql"

  "fmt"
"log"
	_ "github.com/lib/pq"
)

/*
-- لا تستخدم "USE pointplus;" في PostgreSQL، يتم تحديد قاعدة البيانات في الاتصال

-- استعلام عرض البيانات
SELECT * FROM Coustmer;

-- إنشاء جدول users
CREATE TABLE users (
    id SERIAL UNIQUE,
    phone CHAR(20),
    name_company VARCHAR(88),
    pass VARCHAR(25)
);

-- إنشاء جدول products
CREATE TABLE products (
    id SERIAL UNIQUE,
    company_id INTEGER,
    name_product VARCHAR(35),
    poirse INTEGER NOT NULL DEFAULT 1 CHECK (poirse >= 1),
    points INTEGER NOT NULL DEFAULT 0 CHECK (points >= 0)
);

-- إنشاء جدول Coustmer
CREATE TABLE Coustmer (
    phone_Coustmer CHAR(20) NOT NULL PRIMARY KEY,
    points INTEGER NOT NULL DEFAULT 0 CHECK (points >= 0)
);

*/




func AddUser(db *sql.DB, phone, nameCompany, password string) error {
    _, err := db.Exec("INSERT INTO users (phone, name_company, pass) VALUES ($1, $2, $3)", phone, nameCompany, password)
    if err != nil {
        return fmt.Errorf("خطأ في الإضافة: %v", err)
    }
    fmt.Println("✅ تم إضافة المستخدم بنجاح")
    return nil
}

func LoginUser(db *sql.DB, phone string, password string) bool {
    var exists bool
    err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM users WHERE phone = $1 AND pass = $2)", phone, password).Scan(&exists)
    if err != nil {
        log.Println("خطأ في تسجيل الدخول:", err)
        return false
    }
    return exists
}

func DeleteUser(db *sql.DB, phone string) error {
    _, err := db.Exec("DELETE FROM users WHERE phone = $1", phone)
    if err != nil {
        return fmt.Errorf("خطأ في الحذف: %v", err)
    }
    fmt.Println("🗑️ تم حذف المستخدم بنجاح")
    return nil
}



func AddProduct(db *sql.DB, companyID int, name string, poirse int, points int) error {
    _, err := db.Exec(`
        INSERT INTO products (company_id, name_product, poirse, points)
        VALUES ($1, $2, $3, $4)
    `, companyID, name, poirse, points)

    if err != nil {
        return fmt.Errorf("خطأ في إضافة المنتج: %v", err)
    }

    fmt.Println("✅ تم إضافة المنتج بنجاح")
    return nil
}

func GetProductsByCompany(db *sql.DB, companyID int) ([]map[string]interface{}, error) {
    rows, err := db.Query(`
        SELECT id, name_product, poirse, points
        FROM products
        WHERE company_id = $1
    `, companyID)
    if err != nil {
        return nil, fmt.Errorf("خطأ في جلب المنتجات: %v", err)
    }
    defer rows.Close()

    var products []map[string]interface{}
    for rows.Next() {
        var id, poirse, points int
        var name string
        if err := rows.Scan(&id, &name, &poirse, &points); err != nil {
            return nil, err
        }

        product := map[string]interface{}{
            "id":     id,
            "name":   name,
            "poirse": poirse,
            "points": points,
        }
        products = append(products, product)
    }

    return products, nil
}

func UpdateProduct(db *sql.DB, productID int, name string, poirse int, points int) error {
    _, err := db.Exec(`
        UPDATE products
        SET name_product = $1, poirse = $2, points = $3
        WHERE id = $4
    `, name, poirse, points, productID)

    if err != nil {
        return fmt.Errorf("خطأ في تعديل المنتج: %v", err)
    }

    fmt.Println("✏️ تم تعديل المنتج بنجاح")
    return nil
}



func AddOrCreatePoints(db *sql.DB, phone string, pointsToAdd int) error {
    // نحاول التحديث أولاً
    result, err := db.Exec(`
        UPDATE Coustmer
        SET points = points + $1
        WHERE phone_Coustmer = $2
    `, pointsToAdd, phone)

    if err != nil {
        return fmt.Errorf("خطأ في التحديث: %v", err)
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("خطأ في التحقق من عدد الصفوف: %v", err)
    }

    // إذا لم يتم تحديث أي صف، ننشئ رقم جديد
    if rowsAffected == 0 {
        _, err := db.Exec(`
            INSERT INTO Coustmer (phone_Coustmer, points)
            VALUES ($1, $2)
        `, phone, pointsToAdd)
        if err != nil {
            return fmt.Errorf("خطأ في الإنشاء: %v", err)
        }
        fmt.Println("✅ تم إنشاء الرقم وإضافة النقاط")
    } else {
        fmt.Println("✅ تم تحديث النقاط بنجاح")
    }

    return nil
}

func UpdatePoints(db *sql.DB, phone string, change int) error {
    var currentPoints int
    err := db.QueryRow(`
        SELECT points FROM Coustmer WHERE phone_Coustmer = $1
    `, phone).Scan(&currentPoints)

    if err == sql.ErrNoRows {
        return fmt.Errorf("❌ الرقم غير موجود")
    } else if err != nil {
        return fmt.Errorf("خطأ في جلب النقاط الحالية: %v", err)
    }

    newPoints := currentPoints + change
    if newPoints < 0 {
        return fmt.Errorf("❌ لا توجد نقاط كافية، النقاط الحالية: %d", currentPoints)
    }

    _, err = db.Exec(`
        UPDATE Coustmer
        SET points = $1
        WHERE phone_Coustmer = $2
    `, newPoints, phone)

    if err != nil {
        return fmt.Errorf("خطأ في تعديل النقاط: %v", err)
    }

    fmt.Println("✅ تم تعديل النقاط بنجاح، النقاط الجديدة:", newPoints)
    return nil
}