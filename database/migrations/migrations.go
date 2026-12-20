package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_19_065945_create_projects_table", Run: createProjectsTable},
	{Name: "2026_12_19_065954_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_19_070001_create_chats_table", Run: createChatsTable},
	{Name: "2026_12_19_070016_create_chatposts_table", Run: createChatpostsTable},
	{Name: "2026_12_19_070024_create_threads_table", Run: createThreadsTable},
	{Name: "2026_12_19_070029_create_bookmark_table", Run: createBookmarkTable},
}
