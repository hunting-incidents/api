-- Run in transaction
BEGIN;

INSERT INTO roles (name)
VALUES ('admin');

INSERT INTO users (username, email)
VALUES ('necross', 'necross.silverlight@proton.me');

INSERT INTO user_history (user_id, description)
SELECT id,
    'User created'
FROM users
WHERE username = 'necross';

INSERT INTO users_roles (user_id, role_id)
SELECT users.id,
    roles.id
FROM users,
    roles
WHERE users.username = 'necross'
    AND roles.name = 'admin';

INSERT INTO incident_status (label, description)
VALUES (
        'En attente',
        'Incident en attente de traitement'
    ),
    (
        'Vérifié',
        'Incident vérifié'
    ),
    (
        'Non vérifiable',
        'Incident non vérifiable'
    ),
    (
        'Rejeté',
        'Incident rejeté'
    );

INSERT INTO incident_types (label, description)
VALUES (
        'Menace',
        'Menace directe ou indirecte, verbale ou physique de la part d''un chasseur.'
    ),
    ('Blessure', 'Blessure causé par un chasseur'),
    ('Mort', 'Mort causé par un chasseur'),
    (
        'Destruction',
        'Destruction de biens causé par un chasseur'
    ),
    (
        'Autre',
        'Autre type d''incident lié à la chasse'
    );

INSERT INTO incident_targets (label, description)
VALUES (
        'Humain',
        'L''incident touche directement un humain'
    ),
    (
        'Animal de companie',
        'L''incident touche un animal de companie (chien, chat, lapin, etc.)'
    ),
    (
        'Animal d''élevage',
        'L''incident touche un animal d''élevage (vache, mouton, poule, etc.)'
    ),
    (
        'Faune sauvage protégée',
        'L''incident touche un animal sauvage protégé'
    ),
    (
        'Batiment',
        'L''incident touche un batiment (maison, grange, etc.)'
    ),
    (
        'Véhicule',
        'L''incident touche un véhicule (voiture, moto, vélo, etc.)'
    );

INSERT INTO incident_causes (label, description)
VALUES (
        'Inconnue',
        'Cause de l''incident inconnue'
    ),
    (
        'Alcool',
        'Alcoolisation du chasseur'
    ),
    (
        'Drogue',
        'Prise de drogue par le chasseur'
    ),
    (
        'Viellese',
        'Accident causé par des facteur de dégradation lié à l''age'
    ),
    (
        'Inexpérience',
        'Accident causé par l''inexpérience du chasseur'
    ),
    (
        'Non respect des règles de sécurité',
        'Accident causé par le non respect des règles de sécurité'
    ),
    (
        'Mauvaise manipulation',
        'Accident causé par une mauvaise manipulation de l''arme'
    ),
    (
        'Autre',
        'Autre cause d''incident'
    );

COMMIT;