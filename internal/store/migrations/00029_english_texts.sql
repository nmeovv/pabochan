-- +goose Up
UPDATE boards SET title='Rooms', description='Watch YouTube together and chat' WHERE slug='rooms';
UPDATE threads SET subject='Shared room' WHERE board='rooms' AND sticky AND subject='Общая';
UPDATE posts SET body='In the shared room everyone takes turns adding videos, up to 15 minutes each.'
WHERE id IN (SELECT id FROM rooms) AND body='Общая комната: видео добавляют все по очереди, каждое до 15 минут.';
UPDATE posts SET capcode=CASE capcode WHEN 'Уборщик' THEN 'Janitor' WHEN 'Модератор' THEN 'Moderator'
    WHEN 'Владелец доски' THEN 'Board owner' WHEN 'Админ' THEN 'Admin' ELSE capcode END
WHERE capcode<>'';
UPDATE post_reactions SET emoji='Custom' WHERE emoji='Кастомные';

-- +goose Down
UPDATE post_reactions SET emoji='Кастомные' WHERE emoji='Custom';
UPDATE posts SET capcode=CASE capcode WHEN 'Janitor' THEN 'Уборщик' WHEN 'Moderator' THEN 'Модератор'
    WHEN 'Board owner' THEN 'Владелец доски' WHEN 'Admin' THEN 'Админ' ELSE capcode END
WHERE capcode<>'';
UPDATE posts SET body='Общая комната: видео добавляют все по очереди, каждое до 15 минут.'
WHERE id IN (SELECT id FROM rooms) AND body='In the shared room everyone takes turns adding videos, up to 15 minutes each.';
UPDATE threads SET subject='Общая' WHERE board='rooms' AND sticky AND subject='Shared room';
UPDATE boards SET title='Комнаты', description='Общий просмотр YouTube с чатом' WHERE slug='rooms';
