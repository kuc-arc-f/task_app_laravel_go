package ApiTaskItem

import (
    "context"
    //"crypto/rand"
    "encoding/json"
    "errors"
    "fmt"
    //"math/big"
    "strings"
    "time"

    //laravel "go.laravel.com"
    "go.laravel.com/db"
    "go.laravel.com/task"    
    "go.laravel.com/web"
)

type NewPost struct {
    ProjectId   int64 `json:"project_id"`
    UserId     int64 `json:"user_id"`
    Title     string `json:"title"`
    Complete     int64 `json:"complete"`
    StartDate     int64 `json:"start_date"`
    Status     string `json:"status"`
}
type ListReq struct {
    ProjectId   int64 `json:"project_id"`    
}

type VerifyReq struct {
    Email     string `json:"email"`
    Code      string `json:"code"`
}
type DeleteReq struct {
    Id int64 `json:"id"`
}

type UpdateReq struct {
    Id          int64      `json:"id"`
    ProjectId   int64 `json:"project_id"`
    UserId     int64 `json:"user_id"`
    Title     string `json:"title"`
    Complete     int64 `json:"complete"`
    StartDate     int64 `json:"start_date"`
    Status     string `json:"status"`
}

type User struct {
    Id          int64      `json:"id"`
    Title       string     `json:"title"`
    Content     string     `json:"content"`
    CreatedAt *time.Time   `json:"created_at"`
    UpdatedAt *time.Time   `json:"updated_at"`
}
type userSummary struct {
    ID   int64  `json:"id"`
    Name string `json:"name"`
}

type OutputRes struct {
    Ret         int64       `json:"ret"`
    Message     string      `json:"message"`
    Data        string      `json:"data"`
}
const (
    otpTTL         = 10 * time.Minute
    otpCooldown    = 60 * time.Second
    otpMaxAttempts = 5

    purposeVerifyEmail = "verify_email"
    purposeLogin       = "login"
)

func normEmail(s string) (string, bool) {
    s = strings.ToLower(strings.TrimSpace(s))
    if len(s) > 254 {
        return "", false
    }
    return s, true
}
var errTooSoon = errors.New("otp requested too soon")

func Add(r *web.Request) *web.Response {
    fmt.Printf("# Add-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("project_id=%v\n", req.ProjectId)
    fmt.Printf("Complete=%v\n", req.Complete)
    fmt.Printf("StartDate=%v\n", req.StartDate)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `INSERT INTO task_item 
            (title, content, project_id, complete, start_date, status, user_id) 
            VALUES 
            (?, '', ?, ? , ? 
            , ?, ?)`, 
            req.Title, req.ProjectId, req.Complete, req.StartDate, 
            req.Status, req.UserId)
            if err != nil {
                fmt.Printf("err%v\n", err)
                return err
            }
            return err
        },
    )
    if err != nil {
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }

    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func Delete(r *web.Request) *web.Response {
    fmt.Printf("# Delete-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[DeleteReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("id=%v\n", req.Id)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `DELETE FROM task_item 
            WHERE id = ?`, 
            req.Id)
            if err != nil {
                fmt.Printf("err%v\n", err)
                return err
            }
            return err
        },
    )
    if err != nil {
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func List(r *web.Request) *web.Response {
    fmt.Printf("# List-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[ListReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("name=%v\n", req.ProjectId)
    type ListData struct {
        Id   int64 `json:"id"`
        ProjectId   int64 `json:"project_id"`
        UserId     int64 `json:"user_id"`
        Title     string `json:"title"`
        Complete     int64 `json:"complete"`
        StartDate     int64 `json:"start_date"`
        Status     string `json:"status"`
    }  
    projects, err := db.Select[ListData](
        r, "select * from task_item WHERE project_id = ? ORDER BY id DESC", req.ProjectId)
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("projects.len=%v\n", len(projects))    
    json2, err := json.Marshal(projects)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    outData = OutputRes{Ret: 1, Message: "", Data: string(json2)}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func Update(r *web.Request) *web.Response {
    fmt.Printf("# Update-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[UpdateReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("id=%v\n", req.Id)
    fmt.Printf("Title=%v\n", req.Title)
    fmt.Printf("project_id=%v\n", req.ProjectId)
    fmt.Printf("Complete=%v\n", req.Complete)
    fmt.Printf("StartDate=%v\n", req.StartDate)
    fmt.Printf("Status=%v\n", req.Status)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `UPDATE task_item 
            SET title = ? ,
            complete= ? ,
            start_date = ? ,
            status = ?
            WHERE id= ?`, 
            req.Title, req.Complete, req.StartDate, 
            req.Status,
            req.Id)
            if err != nil {
                fmt.Printf("err%v\n", err)
                return err
            }
            return err
        },
    )
    if err != nil {
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }

    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}
