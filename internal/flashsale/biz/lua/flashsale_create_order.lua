-- flashsale_create_order.lua
-- 一次 Redis EVAL 完成：限流检查 + 去重 + 库存扣减 + 记录购买 + 初始化结果
--
-- KEYS:
--   1 = fs:rate:user:{userID}     -- 限流计数器
--   2 = fs:bought:{userID}:{gid}  -- 购买去重
--   3 = fs:stock:{gid}            -- 库存
--   4 = fs:result:{orderNo}       -- 异步结果
--
-- ARGV:
--   1 = rate_limit  (e.g. 5)
--   2 = count       (e.g. 1)
--   3 = orderNo     (e.g. FS20260720...)
--   4 = goodsID     (e.g. 1001)
--   5 = price       (e.g. 899900)
--   6 = resultTTL   (e.g. 300)
--
-- Returns: {status, reason, orderNo}
--   status 1=success, 0=rate_limited, -1=already_bought, -2=sold_out

local rate_key   = KEYS[1]
local buy_key    = KEYS[2]
local stock_key  = KEYS[3]
local result_key = KEYS[4]

local rate_limit = tonumber(ARGV[1])
local count      = tonumber(ARGV[2])
local order_no   = ARGV[3]
local goods_id   = ARGV[4]
local price      = ARGV[5]
local result_ttl = tonumber(ARGV[6])

-- 1. 限流：INCR + EXPIRE
local current = redis.call('INCR', rate_key)
if current == 1 then
    redis.call('EXPIRE', rate_key, 1)
end
if current > rate_limit then
    return {0, 'rate_limited', ''}
end

-- 2. 去重：检查是否已购买
if redis.call('EXISTS', buy_key) == 1 then
    return {0, 'already_bought', ''}
end

-- 3. 库存扣减（原子 DECRBY）
local stock = redis.call('DECRBY', stock_key, count)
if stock < 0 then
    redis.call('INCRBY', stock_key, count)  -- 回滚
    return {0, 'sold_out', ''}
end

-- 4. 记录购买（24小时过期）
redis.call('SET', buy_key, '1', 'EX', 86400)

-- 5. 初始化异步结果（处理中状态）
redis.call('HSET', result_key,
    'status',    '0',
    'message',   '处理中',
    'order_no',  order_no,
    'goods_id',  goods_id,
    'pay_amount', price)
redis.call('EXPIRE', result_key, result_ttl)

return {1, 'success', order_no}
