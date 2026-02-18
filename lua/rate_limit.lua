-- KEYS[1]: rate limit key (e.g., "ratelimit:user123")
-- ARGV[1]: current_time (Unix timestamp in seconds)
-- ARGV[2]: window_size (seconds, e.g., 60)
-- ARGV[3]: max_requests (e.g., 10)

local current_time = tonumber(ARGV[1])
local window_size = tonumber(ARGV[2])
local max_requests = tonumber(ARGV[3])

-- Calculate window start (align to window boundaries)
local window_start = current_time - (current_time % window_size)
local key = KEYS[1] .. ":" .. tostring(window_start)

-- Get current count or initialize
local current_count = redis.call('GET', key)
if not current_count then
    current_count = 0
    -- Set expiry slightly longer than window to handle edge cases
    redis.call('SETEX', key, window_size * 2, 0)
end

-- Check limit
if tonumber(current_count) >= max_requests then
    return 0  -- REJECTED
else
    redis.call('INCR', key)
    return 1  -- ALLOWED
end
