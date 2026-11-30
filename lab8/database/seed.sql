USE assembler_db;

INSERT INTO categories (id, name) VALUES
                                      (1, 'Пересилання даних'),
                                      (2, 'Арифметичні та логічні оператори'),
                                      (3, 'Розгалуження, цикли, процедури'),
                                      (4, 'Пересилання даних'),
                                      (5, 'Цикли');

INSERT INTO elements (id, name, syntax, example, category_id, photo) VALUES
                                                                         (1, 'MOV', 'MOV приймач, джерело', 'mov eax, 5', 1, NULL),
                                                                         (2, 'XCHG', 'XCHG операнд1, операнд2', 'xchg eax, ebx', 1, NULL),
                                                                         (3, 'ADD', 'ADD приймач, джерело', 'add eax, ebx', 2, NULL),
                                                                         (4, 'SUB', 'SUB приймач, джерело', 'sub eax, 1', 2, NULL),
                                                                         (6, 'MUL', 'MUL множник', 'mul ecx', 2, NULL);

INSERT INTO parameters (id, name, units) VALUES
                                             (1, 'Розмір операнда', 'біт'),
                                             (2, 'Кількість операндів', 'шт'),
                                             (3, 'Змінює прапорці', ''),
                                             (4, 'Тактів', 'такт'),
                                             (5, 'Розмір команди', 'байт');

INSERT INTO element_parameters (id, element_id, parameter_id, value) VALUES
                                                                         (1, 1, 1, '32'),
                                                                         (2, 1, 2, '24'),
                                                                         (3, 2, 2, '2'),
                                                                         (4, 2, 3, 'ZF, CF'),
                                                                         (6, 4, 3, 'ZF');