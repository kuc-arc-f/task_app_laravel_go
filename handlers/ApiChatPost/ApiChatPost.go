package ApiChatPost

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
    ChatId     int64 `json:"chat_id"`
    UserId     int64 `json:"user_id"`
    Body     string `json:"body"`
}
type ListPost struct {
    ChatId     int64 `json:"chat_id"`
}
type DeleteReq struct {
    Id int64 `json:"id"`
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
    fmt.Printf("Body=%s\n", req.Body)

    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `INSERT INTO chat_post 
            (chat_id, user_id, body, created_at)
             VALUES 
             (?, ?, ?, NOW())`, 
             req.ChatId, req.UserId, req.Body)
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
    fmt.Printf("# Add-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[ListPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("ChatId=%v\n", req.ChatId)

    type ListData struct {
        Id     string `json:"id"`
        ChatId int64 `json:"chat_id"`
        UserId int64 `json:"user_id"`
        Body        string `json:"body"`
        CreatedDate string `json:"created_date"`
        Name        string `json:"name"`
    }
    projects, err := db.Select[ListData](
        r, `SELECT chat_post.id
        , chat_post.chat_id
        ,chat_post.user_id
        ,chat_post.title
        ,chat_post.body
        ,TO_CHAR(chat_post.created_at, 'YYYY-MM-DD') AS created_date
        ,users.name
        FROM chat_post
        LEFT OUTER JOIN users ON
        (users.id = chat_post.user_id)
        WHERE chat_post.chat_id = ?
        ORDER BY chat_post.id DESC   
        LIMIT 1000
        `, req.ChatId)
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("projects.len=%v\n", len(projects))
    var user_id int64 = 0
    type OutItem struct {
        Id string `json:"id"`
        Name string `json:"name"`
    }    
    fmt.Printf("user_id=%v\n", user_id)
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
            `DELETE FROM chat_post 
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
