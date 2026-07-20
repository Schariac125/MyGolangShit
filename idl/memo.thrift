namespace go memo

struct BaseResponse{
    1: i64 code,
    2: string message,
}

struct RegisterReq{
    1: string name,
    2: string password,
}

struct LoginReq{
    1: string name,
    2: string password,
}

struct LoginResp{
    1: string token,
    2: i64 userId,
    3: string username,
}

struct CreateMemoReq{
    1: string title (api.body="title"),
    2: string content (api.body="content"),
    3: string status (api.body="status"),
    4: optional i64 start_time (api.body="start_time"),
    5: optional i64 end_time (api.body="end_time"),
}

struct UpdateMemoReq{
    1: i64 id (api.path="id"),
    2: optional string title (api.body="title"),
    3: optional string content (api.body="content"),
    4: optional string status (api.body="status"),
    5: optional i64 start_time (api.body="start_time"),
    6: optional i64 end_time (api.body="end_time"),
}

struct ListMemoReq{
    1: optional string status (api.query="status"),
    2: optional string keyword (api.query="keyword"),
    3: optional i64 page (api.query="page"),
    4: optional i64 pageSize (api.query="pageSize"),
    5: optional i64 start_time_after (api.query="start_time_after"),
    6: optional i64 start_time_before (api.query="start_time_before"),
    7: optional i64 end_time_after (api.query="end_time_after"),
    8: optional i64 end_time_before (api.query="end_time_before"),
}

struct BatchDeleteMemoReq{
    1: string status (api.body="status"),
}

struct Memo{
    1: i64 id,
    2: i64 userId,
    3: string title,
    4: string content,
    5: string status,
    6: optional i64 start_time,
    7: optional i64 end_time,
    8: i64 createdAt,
    9: i64 updatedAt,
}

struct PaginatedMemoList{
    1: list<Memo> memos,
    2: i64 total,
    3: i64 page,
    4: i64 pageSize,
}

service UserService {
    BaseResponse Register(
        1: RegisterReq req
    )(api.post="/api/register"),

    LoginResp Login(
        1: LoginReq req
    )(api.post="/api/login"),
}

service MemoService {
    Memo CreateMemo(
        1: CreateMemoReq req
    )(api.post="/api/memos"),

    Memo UpdateMemo(
        1: UpdateMemoReq req
    )(api.put="/api/memos/:id"),

    PaginatedMemoList ListMemos(
        1: ListMemoReq req
    )(api.get="/api/memos"),

    BaseResponse DeleteMemo(
        1: i64 id (api.path="id")
    )(api.delete="/api/memos/:id"),

    BaseResponse BatchDeleteMemos(
        1: BatchDeleteMemoReq req
    )(api.delete="/api/memos"),
}