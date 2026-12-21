local refillPerSecond = tonumber(ARGV[1])
local capacity        = tonumber(ARGV[2])
local redisTime       = redis.call('TIME')
local nowMs           = redisTime[1] * 1000 + math.floor(redisTime[2] / 1000)

local saved        = redis.call('HMGET', KEYS[1], 'tokens', 'lastRefillMs')
local tokens       = tonumber(saved[1]) or capacity
local lastRefillMs = tonumber(saved[2]) or nowMs

local elapsedSeconds = math.max(0, nowMs - lastRefillMs) / 1000
tokens = math.min(capacity, tokens + elapsedSeconds * refillPerSecond)

if tokens < 1 then
  return 0
end

tokens = tokens - 1
local msToRefillFully = math.ceil(capacity / refillPerSecond * 1000)
redis.call('HSET', KEYS[1], 'tokens', tostring(tokens), 'lastRefillMs', nowMs)
redis.call('PEXPIRE', KEYS[1], msToRefillFully + 1000)
return 1
