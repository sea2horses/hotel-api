-- Datos tomados de https://stemt323.github.io/ProyectoHotelero/contenido.json
-- Upsert: re-ejecutable sin duplicar.

INSERT INTO hotel (id, name, location, address, hours, email, phone, socials) VALUES
(1, 'Bruma del Pacífico', 'San Juan del Sur, Nicaragua',
 'Lomas de la bahía, San Juan del Sur, Rivas, Nicaragua',
 'Todos los días, de 7:00 a. m. a 9:00 p. m.',
 'hola@brumadelpacifico.example', '+505 0000 0000',
 '[{"name":"Instagram","url":"https://www.instagram.com/"},{"name":"Facebook","url":"https://www.facebook.com/"}]')
ON CONFLICT (id) DO UPDATE SET
 name=EXCLUDED.name, location=EXCLUDED.location, address=EXCLUDED.address, hours=EXCLUDED.hours,
 email=EXCLUDED.email, phone=EXCLUDED.phone, socials=EXCLUDED.socials;

INSERT INTO rooms (id, name, category, description, detail, guests, price, area, bed, image, image_alt, amenities, sort) VALUES
('jardin', 'Habitación Jardín', 'Clásica',
 'Una habitación fresca y tranquila entre los árboles del jardín.',
 'La luz de la mañana se filtra entre las hojas y llega hasta el balcón. Una cama king, fibras tejidas y una pequeña zona de lectura hacen de esta habitación una buena base para explorar la costa.',
 2, 125, 28, '1 cama king', 'habitacion-jardin.webp',
 'Cama con ropa blanca y balcón frente al jardín tropical',
 ARRAY['Balcón privado','Aire acondicionado','Wi-Fi','Ducha de lluvia','Cafetera'], 1),
('suite-terraza', 'Suite Terraza', 'Vista al mar',
 'Una terraza privada para empezar el día con la bahía a tus pies.',
 'Abre las puertas, sirve un café y mira cómo cambia la luz sobre el Pacífico. La suite tiene cama king, un sofá cama y una terraza amueblada para alargar las tardes.',
 3, 175, 38, '1 cama king y sofá cama', 'suite-terraza.webp',
 'Suite con cama king y terraza abierta al océano Pacífico',
 ARRAY['Terraza privada','Vista al mar','Aire acondicionado','Wi-Fi','Ducha de lluvia','Cafetera'], 2),
('suite-bruma', 'Suite Bruma', 'Suite principal',
 'Más espacio para quedarse, con una sala abierta al verde de la costa.',
 'La suite reúne un dormitorio con cama king, una sala para compartir y una terraza donde el jardín se abre hacia el mar. Sus materiales cálidos y la sombra natural invitan a pasar tiempo dentro y fuera.',
 4, 235, 54, '1 cama king y sofá cama doble', 'suite-bruma.webp',
 'Suite amplia con sala, fibras naturales y terraza rodeada de vegetación',
 ARRAY['Sala privada','Terraza privada','Vista al mar','Aire acondicionado','Wi-Fi','Minibar','Cafetera'], 3)
ON CONFLICT (id) DO UPDATE SET
 name=EXCLUDED.name, category=EXCLUDED.category, description=EXCLUDED.description, detail=EXCLUDED.detail,
 guests=EXCLUDED.guests, price=EXCLUDED.price, area=EXCLUDED.area, bed=EXCLUDED.bed, image=EXCLUDED.image,
 image_alt=EXCLUDED.image_alt, amenities=EXCLUDED.amenities, sort=EXCLUDED.sort;

INSERT INTO services (id, name, description, detail, image, image_alt, sort) VALUES
('piscina', 'Piscina al aire libre',
 'Un baño con vista a la bahía y tumbonas a la sombra de las palmeras.',
 'Abierta todos los días de 8:00 a. m. a 7:00 p. m. Hay toallas disponibles en recepción.',
 'piscina.webp', 'Piscina infinita con tumbonas y vegetación frente al Pacífico', 1),
('restaurante', 'Mesa de costa',
 'Cocina de temporada con productos de la región, servida en nuestra terraza.',
 'Desayuno de 7:00 a 10:30 a. m. y cena de 6:00 a 9:00 p. m.',
 'restaurante.webp', 'Restaurante abierto con mesa puesta y luz cálida de la tarde', 2),
('experiencias', 'La costa de cerca',
 'Caminatas a miradores, recorridos por la bahía y salidas hacia las playas del sur.',
 'Consulta en recepción las actividades recreativas y los recorridos previstos para cada día.',
 'costa.webp', 'Playa del Pacífico vista desde un mirador con vegetación tropical', 3),
('wifi', 'Wi-Fi', 'Conexión incluida en habitaciones y áreas comunes.', NULL, NULL, NULL, 4),
('estacionamiento', 'Estacionamiento', 'Espacios de cortesía dentro del establecimiento.', NULL, NULL, NULL, 5),
('habitacion', 'Servicio a la habitación', 'Pedidos de la carta y bebidas de 7:00 a. m. a 9:00 p. m.', NULL, NULL, NULL, 6)
ON CONFLICT (id) DO UPDATE SET
 name=EXCLUDED.name, description=EXCLUDED.description, detail=EXCLUDED.detail,
 image=EXCLUDED.image, image_alt=EXCLUDED.image_alt, sort=EXCLUDED.sort;

INSERT INTO offers (id, name, tag, description, conditions, room_id, image, image_alt, min_nights, exact_guests, discount_pct, only_night, sort) VALUES
('escapada-pacifico', 'Escapada al Pacífico', '10 % en tu estancia',
 'Dos noches frente a la bahía, con desayuno para dos y tiempo para descubrir la costa.',
 ARRAY['Mínimo de dos noches consecutivas en la Suite Terraza.',
       'Para dos huéspedes. No acumulable con otras ofertas.',
       'Vigente todo el año, excepto Semana Santa y del 24 de diciembre al 2 de enero.'],
 'suite-terraza', 'costa.webp', 'Oleaje suave en una playa rodeada de colinas verdes',
 2, 2, 10, NULL, 1),
('tres-noches', 'La tercera noche, con calma', '20 % en la tercera noche',
 'Alarga la estancia con una noche adicional y una tarde libre junto a la piscina.',
 ARRAY['Mínimo de tres noches en la Habitación Jardín.',
       'El descuento se aplica únicamente a la tercera noche. No acumulable.',
       'Vigente de domingo a jueves, excepto fines de semana festivos.'],
 'jardin', 'piscina.webp', 'Piscina del hotel rodeada de palmeras y tumbonas',
 3, NULL, 20, 3, 2)
ON CONFLICT (id) DO UPDATE SET
 name=EXCLUDED.name, tag=EXCLUDED.tag, description=EXCLUDED.description, conditions=EXCLUDED.conditions,
 room_id=EXCLUDED.room_id, image=EXCLUDED.image, image_alt=EXCLUDED.image_alt, min_nights=EXCLUDED.min_nights,
 exact_guests=EXCLUDED.exact_guests, discount_pct=EXCLUDED.discount_pct, only_night=EXCLUDED.only_night, sort=EXCLUDED.sort;
