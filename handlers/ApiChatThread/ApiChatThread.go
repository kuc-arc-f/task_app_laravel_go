package ApiChatThread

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
    ChatPostId   int64 `json:"chat_post_id"`
    Body         string `json:"body"`
}
type ListPost struct {
    ChatPostId   int64 `json:"chat_post_id"`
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
    fmt.Printf("body=%s\n", req.Body)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `INSERT INTO threads 
            (chat_id, user_id , chat_post_id, body , created_at) 
            VALUES 
            (?, ?, ?, ?, NOW())`, 
            req.ChatId, req.UserId, 
            req.ChatPostId, req.Body)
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
    fmt.Printf("ChatPostId=%v\n", req.ChatPostId)

    type ListData struct {
        Id string `json:"id"`
        ChatId     int64 `json:"chat_id"`
        UserId     int64 `json:"user_id"`
        ChatPostId   int64 `json:"chat_post_id"`
        Body         string `json:"body"`        
        CreatedDate         string `json:"created_date"`
        Name         string `json:"name"`
    }
    items, err := db.Select[ListData](
        r, `SELECT 
        threads.id
        ,threads.chat_id
        ,threads.chat_post_id
        ,threads.user_id
        ,threads.title
        ,threads.body
        ,TO_CHAR(threads.created_at, 'YYYY-MM-DD') AS created_date
        ,users.name
        FROM threads
        INNER JOIN chat_post ON
        (threads.chat_post_id = chat_post.id)        
        LEFT OUTER JOIN users ON
        (users.id = threads.user_id)
        WHERE threads.chat_post_id = ?
        ORDER BY threads.id DESC
        LIMIT 1000;
        `, req.ChatPostId)
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("items.len=%v\n", len(items))
    var user_id int64 = 0
    type OutItem struct {
        Id string `json:"id"`
        Name string `json:"name"`
    }    
    fmt.Printf("user_id=%v\n", user_id)
    json2, err := json.Marshal(items)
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
    fmt.Printf("Id=%v\n", req.Id)

    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `DELETE FROM threads 
            WHERE
            id = ?`, 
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

