-- Run in transaction
BEGIN;

INSERT INTO rights (name)
VALUES ('admin'),
       ('event_management');

INSERT INTO users (username, email)
VALUES ('necross', 'necross.silverlight@proton.me');

INSERT INTO user_history (user_id, description)
SELECT id,
    'User created'
FROM users
WHERE username = 'necross';

INSERT INTO users_rights (user_id, right_id)
SELECT users.id, rights.id
FROM users, rights
WHERE users.username = 'necross';

COMMIT;