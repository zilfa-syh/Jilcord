package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_24_000001_identity", Run: addIdentity},
	{Name: "2026_12_24_000002_communities", Run: createCommunityTables},
	{Name: "2026_12_24_000003_history_revision", Run: addHistoryRevision},
	{Name: "2026_12_24_000004_social", Run: createSocialTables},
	{Name: "2026_12_24_000005_interactions", Run: addInteractions},
	{Name: "2026_12_24_000006_voice_sessions", Run: createVoiceSessions},
	{Name: "2026_12_24_000007_media_epoch", Run: addMediaEpoch},
	{Name: "2026_12_24_000008_voice_invites", Run: createVoiceInvites},
}
