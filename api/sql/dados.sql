insert into usuarios (name, nick, email, password) values
('Usuario 1', 'user1', 'user1@gmail.com', '$2a$10$CFjKk2dTeG0PQ04NXryT..BOd8/0eAgkAANCHqNcjrGviZXVFfxh.'),
('Usuario 2', 'user2', 'user2@gmail.com', '$2a$10$CFjKk2dTeG0PQ04NXryT..BOd8/0eAgkAANCHqNcjrGviZXVFfxh.'),
('Usuario 3', 'user3', 'user3@gmail.com', '$2a$10$CFjKk2dTeG0PQ04NXryT..BOd8/0eAgkAANCHqNcjrGviZXVFfxh.');

insert into seguidores (usuario_id, seguidor_id) values
(1, 2),
(1, 3),
(3, 1);

insert into publicacoes (titulo, conteudo, autor_id) values
('Publicação 1', 'Conteúdo da publicação usuario 1', 1),
('Publicação 2', 'Conteúdo da publicação usuario 2', 2),
('Publicação 3', 'Conteúdo da publicação usaurio 3', 3);