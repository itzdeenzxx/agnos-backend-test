# ER Diagram

## 1. Overview

The database consists of two tables: **staffs** and **patients**.

- **staffs** — Stores hospital staff accounts for authentication and authorization
- **patients** — Stores patient records from hospitals, including data cached from the External Hospital API

The two tables are connected through the `hospital` field as a logical relationship. Access control is enforced at the application layer — staff can only search patients belonging to the same hospital.

## 2. Entity-Relationship Diagram

```mermaid
erDiagram
    STAFFS {
        uuid id PK "Primary Key, Auto-generated UUID v4"
        varchar(100) username UK "Unique, Not Null"
        text password_hash "Not Null, BCrypt hashed"
        varchar(100) hospital "Not Null, Indexed"
        timestamp created_at "Auto-generated"
        timestamp updated_at "Auto-generated"
    }

    PATIENTS {
        uuid id PK "Primary Key, Auto-generated UUID v4"
        varchar(200) first_name_th "ชื่อจริง (Thai)"
        varchar(200) middle_name_th "ชื่อกลาง (Thai)"
        varchar(200) last_name_th "นามสกุล (Thai)"
        varchar(200) first_name_en "First name (English)"
        varchar(200) middle_name_en "Middle name (English)"
        varchar(200) last_name_en "Last name (English)"
        varchar(20) national_id "Indexed — เลขบัตรประชาชนไทย 13 หลัก"
        varchar(20) passport_id "Indexed — Passport number"
        varchar(20) phone_number "Phone number"
        varchar(200) email "Email address"
        varchar(20) date_of_birth "Date of birth (YYYY-MM-DD)"
        varchar(10) gender "M or F"
        varchar(100) hospital "Not Null, Indexed — Hospital scope"
        varchar(50) patient_hn "Hospital Number (HN)"
        timestamp created_at "Auto-generated"
        timestamp updated_at "Auto-generated"
    }

    STAFFS ||--o{ PATIENTS : "searches (same hospital)"
```

## 3. Table Definitions

### 3.1 staffs

| Column        | Type          | Nullable | Constraints       | Description                  |
|--------------|---------------|----------|-------------------|------------------------------|
| id           | UUID          | NOT NULL | **PRIMARY KEY**   | Auto-generated via BeforeCreate hook |
| username     | VARCHAR(100)  | NOT NULL | **UNIQUE INDEX**  | Login username, unique across all hospitals |
| password_hash| TEXT          | NOT NULL | —                 | BCrypt hashed password (never stored plain) |
| hospital     | VARCHAR(100)  | NOT NULL | **INDEX**         | Hospital name — used for patient query scoping |
| created_at   | TIMESTAMP     | NOT NULL | Auto              | Record creation timestamp    |
| updated_at   | TIMESTAMP     | NOT NULL | Auto              | Last update timestamp        |

### 3.2 patients

| Column         | Type          | Nullable | Constraints     | Description                       |
|---------------|---------------|----------|-----------------|-----------------------------------|
| id            | UUID          | NOT NULL | **PRIMARY KEY** | Auto-generated via BeforeCreate hook |
| first_name_th | VARCHAR(200)  | NULL     | —               | ชื่อจริง (ภาษาไทย)                 |
| middle_name_th| VARCHAR(200)  | NULL     | —               | ชื่อกลาง (ภาษาไทย)                 |
| last_name_th  | VARCHAR(200)  | NULL     | —               | นามสกุล (ภาษาไทย)                  |
| first_name_en | VARCHAR(200)  | NULL     | —               | First name (English)              |
| middle_name_en| VARCHAR(200)  | NULL     | —               | Middle name (English)             |
| last_name_en  | VARCHAR(200)  | NULL     | —               | Last name (English)               |
| national_id   | VARCHAR(20)   | NULL     | **INDEX**       | Thai national ID (13 digits)      |
| passport_id   | VARCHAR(20)   | NULL     | **INDEX**       | Passport number                   |
| phone_number  | VARCHAR(20)   | NULL     | —               | Phone number                      |
| email         | VARCHAR(200)  | NULL     | —               | Email address                     |
| date_of_birth | VARCHAR(20)   | NULL     | —               | Date of birth (YYYY-MM-DD format) |
| gender        | VARCHAR(10)   | NULL     | —               | Gender (M = Male, F = Female)     |
| hospital      | VARCHAR(100)  | NOT NULL | **INDEX**       | Hospital scope — determines access |
| patient_hn    | VARCHAR(50)   | NULL     | —               | Hospital Number assigned by HIS   |
| created_at    | TIMESTAMP     | NOT NULL | Auto            | Record creation timestamp         |
| updated_at    | TIMESTAMP     | NOT NULL | Auto            | Last update timestamp             |

## 4. Indexes

| Table    | Index Name                  | Type         | Column(s)   | Purpose                           |
|----------|----------------------------|--------------|-------------|-----------------------------------|
| staffs   | `staffs_pkey`              | PRIMARY KEY  | id          | Primary key constraint            |
| staffs   | `idx_staffs_username`      | UNIQUE INDEX | username    | Fast login lookup, prevent duplicates |
| staffs   | `idx_staffs_hospital`      | INDEX        | hospital    | Query staff by hospital           |
| patients | `patients_pkey`            | PRIMARY KEY  | id          | Primary key constraint            |
| patients | `idx_patients_national_id` | INDEX        | national_id | Search by Thai national ID        |
| patients | `idx_patients_passport_id` | INDEX        | passport_id | Search by passport number         |
| patients | `idx_patients_hospital`    | INDEX        | hospital    | Hospital-scoped queries + filtering |

## 5. Relationship Detail

| Property      | Detail                                                         |
|--------------|----------------------------------------------------------------|
| Type         | Logical relationship (not a Foreign Key)                        |
| Link         | `staffs.hospital` ↔ `patients.hospital` (same string value)    |
| Cardinality  | One Staff → Many Patients (within the same hospital)           |
| Enforcement  | Application layer — JWT carries `hospital`, used in WHERE clause |

### Why logical relationship instead of Foreign Key?

1. **Data source independence** — Patient records can originate from the External Hospital API and have no direct reference to any staff record
2. **Extensibility** — A `hospitals` table can be introduced later without breaking existing queries
3. **Simplicity** — `WHERE hospital = ?` is sufficient for scoping; no JOIN required

### Access Control Example

```
Staff "nurse_a" (hospital: "hospital-a")
  → Can search: patients WHERE hospital = 'hospital-a' ✅
  → Cannot see: patients WHERE hospital = 'hospital-b' ❌

Staff "dr_jane" (hospital: "hospital-b")
  → Can search: patients WHERE hospital = 'hospital-b' ✅
  → Cannot see: patients WHERE hospital = 'hospital-a' ❌
```

## 6. GORM Model Reference

```go
// Staff model
type Staff struct {
    ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
    Username     string    `gorm:"uniqueIndex;not null;size:100"`
    PasswordHash string    `gorm:"not null"`
    Hospital     string    `gorm:"not null;size:100;index"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

// Patient model
type Patient struct {
    ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
    FirstNameTH  string    `gorm:"size:200"`
    MiddleNameTH string    `gorm:"size:200"`
    LastNameTH   string    `gorm:"size:200"`
    FirstNameEN  string    `gorm:"size:200"`
    MiddleNameEN string    `gorm:"size:200"`
    LastNameEN   string    `gorm:"size:200"`
    NationalID   string    `gorm:"size:20;index"`
    PassportID   string    `gorm:"size:20;index"`
    PhoneNumber  string    `gorm:"size:20"`
    Email        string    `gorm:"size:200"`
    DateOfBirth  string    `gorm:"size:20"`
    Gender       string    `gorm:"size:10"`
    Hospital     string    `gorm:"not null;size:100;index"`
    PatientHN    string    `gorm:"size:50"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

Migration is handled automatically via GORM `AutoMigrate` on application startup — tables and indexes are created or updated as needed.
