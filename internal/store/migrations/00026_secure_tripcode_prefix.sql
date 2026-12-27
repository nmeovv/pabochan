-- +goose Up
UPDATE posts SET tripcode = '!' || tripcode WHERE tripcode LIKE '!%' AND tripcode NOT LIKE '!!%';
UPDATE room_videos SET tripcode = '!' || tripcode WHERE tripcode LIKE '!%' AND tripcode NOT LIKE '!!%';
UPDATE telegram_nicks SET tripcode = '!' || tripcode WHERE tripcode LIKE '!%' AND tripcode NOT LIKE '!!%';

-- +goose Down
UPDATE posts SET tripcode = substr(tripcode, 2) WHERE tripcode LIKE '!!%';
UPDATE room_videos SET tripcode = substr(tripcode, 2) WHERE tripcode LIKE '!!%';
UPDATE telegram_nicks SET tripcode = substr(tripcode, 2) WHERE tripcode LIKE '!!%';
