-- Palabrario — Development & Test Seed Data
-- Loaded into postgres-test and CI after SCHEMA_FINAL.sql.

-- 2. Cuentas y Usuarios demo (Contraseña: 'password123' -> hash bcrypt válido cost 10)
INSERT INTO accounts (id_account, email, password_hash, role) VALUES
('b1111111-0000-0000-0000-000000000001', 'admin@palabrario.org', '$2a$10$f6V4aUFb5FkBdEG21Iz1W.5AONrEdWxEKGRtwSzfPEWIwJVe02Rdu', 'ADMIN'),
('b1111111-0000-0000-0000-000000000002', 'silas@palabrario.org', '$2a$10$f6V4aUFb5FkBdEG21Iz1W.5AONrEdWxEKGRtwSzfPEWIwJVe02Rdu', 'EDITOR'),
('b1111111-0000-0000-0000-000000000003', 'gael@palabrario.org', '$2a$10$f6V4aUFb5FkBdEG21Iz1W.5AONrEdWxEKGRtwSzfPEWIwJVe02Rdu', 'LEARNER')
ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id_user, name, user_name, anchor_dialect, total_xp, current_level) VALUES
('b1111111-0000-0000-0000-000000000001', 'Administrador Palabrario', 'admin', 'MX', 15000, 10),
('b1111111-0000-0000-0000-000000000002', 'Silas Lingüista', 'silas_editor', 'MX', 8500, 7),
('b1111111-0000-0000-0000-000000000003', 'Gael Aprendiz', 'gael_learner', 'MX', 4850, 4)
ON CONFLICT (user_name) DO NOTHING;

-- 3. Núcleo Léxico: Palabras canónicas
INSERT INTO words (id_word, lemma, normalized_lemma, part_of_speech, gender, etymology, friendly_blurb, id_origin_region) VALUES
(1, 'popote', 'popote', 'sustantivo', 'MALE', 'Del náhuatl popotl (tallo hueco o paja seca).',
 'Si vas a una taquería en México y pides refresco, te darán un popote. Pero si cruzas fronteras, prepárate: en Colombia es "pitillo", en Argentina "sorbete" o "pajita", y en Chile "bombilla". Una misma pajita, ¡media docena de identidades!',
 'a1111111-0000-0000-0000-000000000001'),

(2, 'apapachar', 'apapachar', 'verbo', 'NEUTRAL', 'Del náhuatl papatzoa (ablandar con cariño o masajes afectuosos).',
 'Catalogada muchas veces como la palabra más hermosa del español mexicano. Los lingüistas y poetas la definen como "acariciar con el alma". Cuando alguien tuvo un día pesado, no le des consejos: dale un buen apapacho.',
 'a1111111-0000-0000-0000-000000000001'),

(3, 'guagua', 'guagua', 'sustantivo', 'NEUTRAL', 'Poligenético: del quechua wawa (bebé) en Sudamérica; origen caribeño para el transporte público.',
 'Una de las palabras trampa más fascinantes del idioma. Si estás en La Habana o en Tenerife y te dicen "corre a la guagua", súbete al camión. Pero si estás en Santiago de Chile o Quito, ¡guagua es un tierno bebé de brazos!',
 'a1111111-0000-0000-0000-000000000008'),

(4, 'chamaco', 'chamaco', 'sustantivo', 'MALE', 'Del maya chamak (niño, muchacho).',
 'Manera entrañable y coloquial de llamar a los niños y adolescentes en México y Centroamérica. Transmite picardía infantil, energía desbordante y cariño popular.',
 'a1111111-0000-0000-0000-000000000001'),

(5, 'coger', 'coger', 'verbo', 'NEUTRAL', 'Del latín colligĕre (juntar, recoger, tomar).',
 'El falso amigo supremo del mundo hispanohablante. Mientras en Madrid tomas el autobús diciendo "voy a coger el bus", en México y Buenos Aires ese verbo es tabú y tiene una fuerte carga sexual explícita. ¡En América di siempre "tomar" o "agarrar"!',
 'a1111111-0000-0000-0000-000000000002'),

(6, 'tianguis', 'tianguis', 'sustantivo', 'MALE', 'Del náhuatl tiyānquiztli (mercado público al aire libre).',
 'El corazón de los barrios mexicanos. No es un supermercado ni un centro comercial: es un laberinto colorido de lonas rosas y amarillas, marchantes gritando ofertas y puestos de comida callejera que se instalan un día a la semana.',
 'a1111111-0000-0000-0000-000000000001'),

(7, 'chamba', 'chamba', 'sustantivo', 'FEMALE', 'Probablemente de "chamber" (cámara de comercio) en el contexto de braceros mexicanos.',
 'Término informal por excelencia para referirse al empleo o al trabajo arduo. Si un amigo te dice "ando en la chamba", significa que está ocupado ganándose el pan.',
 'a1111111-0000-0000-0000-000000000001'),

(8, 'papalote', 'papalote', 'sustantivo', 'MALE', 'Del náhuatl papalotl (mariposa).',
 'Cometa de papel o tela ligera que los niños vuelan en días de viento. Para los antiguos mexicas, su vaivén en el cielo evocaba el vuelo de una mariposa.',
 'a1111111-0000-0000-0000-000000000001'),

(9, 'itacate', 'itacate', 'sustantivo', 'MALE', 'Del náhuatl itacatl (provisión de comida para el camino).',
 'La bendición gastronómica de toda fiesta mexicana: el paquete de comida sobrante que el anfitrión te envuelve con cariño para que recalentado al día siguiente sepa aún mejor.',
 'a1111111-0000-0000-0000-000000000001'),

(10, 'escuincle', 'escuincle', 'sustantivo', 'MALE', 'Del náhuatl itzcuintli (perro sin pelo mexica).',
 'Voz coloquial mexicana para referirse a un niño pequeño e inquieto que no para de correr ni un segundo.',
 'a1111111-0000-0000-0000-000000000001')
ON CONFLICT (id_word) DO NOTHING;

-- 4. Sentidos aprobados (Senses)
INSERT INTO senses (id_sense, id_word, id_region, id_editor, short_definition, definition, is_primary, is_taboo_or_vulgar, cultural_note, cefr_level, usage_frequency, state) VALUES
(101, 1, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Tubo hueco de plástico o papel para sorber bebidas.',
 'Cilindro hueco y delgado utilizado comúnmente para extraer líquidos de un recipiente hacia la boca.',
 true, false, 'En años recientes se ha impulsado el popote biodegradable de semilla de aguacate.', 'A2', 'EVERYDAY', 'APPROVED'),

(102, 2, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Acariciar o consentir con mucho afecto y ternura profunda.',
 'Dar muestras de cariño especialmente cálidas, brindando confort emocional y cercanía protectora.',
 true, false, 'Traspasó fronteras hacia Centroamérica y Colombia por su resonancia poética.', 'B1', 'COMMON', 'APPROVED'),

(103, 3, 'a1111111-0000-0000-0000-000000000006', 'b1111111-0000-0000-0000-000000000002',
 'Autobús o vehículo de transporte colectivo público.',
 'Vehículo automotor de gran capacidad destinado al transporte regular de pasajeros.',
 true, false, 'En las Antillas hispanas y las Islas Canarias es el término estándar de diario.', 'B1', 'EVERYDAY', 'APPROVED'),

(104, 3, 'a1111111-0000-0000-0000-000000000005', 'b1111111-0000-0000-0000-000000000002',
 'Niño pequeño, infante o criatura recién nacida.',
 'Bebé de muy corta edad o que aún no camina.',
 false, false, 'Proviene del quechua; uso generalizado en Chile, Bolivia, Ecuador y Perú.', 'B1', 'COMMON', 'APPROVED'),

(105, 4, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Niño, infante o muchacho joven.',
 'Persona que está en la etapa de la niñez o adolescencia temprana.',
 true, false, 'Muy común en el habla cotidiana urbana y de provincia en México.', 'A2', 'EVERYDAY', 'APPROVED'),

(106, 5, 'a1111111-0000-0000-0000-000000000002', 'b1111111-0000-0000-0000-000000000002',
 'Agarrar, asir, tomar algo con la mano o subirse a un transporte.',
 'Tomar o asir una cosa física o abordar un medio de transporte colectivo.',
 true, false, 'Uso perfectamente formal y cotidiano en toda España peninsular.', 'A1', 'EVERYDAY', 'APPROVED'),

(107, 5, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Practicar el coito / relación sexual (Tabú coloquial).',
 'Término vulgar de uso informal para denotar el acto sexual.',
 false, true, 'En México y Argentina se considera lenguaje vulgar en contextos formales; usar tomar o agarrar.', 'B2', 'SLANG', 'APPROVED'),

(108, 6, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Mercado ambulante tradicional instalado al aire libre.',
 'Bazar o mercado sobre ruedas que se instala temporalmente en calles un día fijo.',
 true, false, 'Patrimonio vivo de la cultura comercial prehispánica mexicana.', 'B1', 'EVERYDAY', 'APPROVED'),

(109, 7, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Empleo, trabajo u ocupación remunerada.',
 'Actividad laboral cotidiana que genera sustento económico.',
 true, false, 'Expresión muy arraigada de orgullo por el esfuerzo honesto.', 'A2', 'EVERYDAY', 'APPROVED'),

(110, 8, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Armazón ligero cubierto de papel o tela que se vuela con el viento sujeto a un hilo.',
 'Juguete volador tradicional atado a una cuerda que se eleva aprovechando las corrientes de aire.',
 true, false, 'En otros países se le conoce como cometa, barrilete, volantín o papalote.', 'A2', 'COMMON', 'APPROVED'),

(111, 9, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Porción de comida para llevar a casa después de una fiesta o reunión.',
 'Provisión de alimentos que se entrega a los invitados o viajeros para consumir posteriormente.',
 true, false, 'Costumbre hospitalaria fundamental en celebraciones familiares de México.', 'B1', 'COMMON', 'APPROVED'),

(112, 10, 'a1111111-0000-0000-0000-000000000001', 'b1111111-0000-0000-0000-000000000002',
 'Niño pequeño, travieso o chiquillo inquieto.',
 'Infante de corta edad, empleado frecuentemente con matiz humorístico o familiar.',
 true, false, 'Deriva del perro xoloitzcuintle por la analogía con los niños juguetones.', 'B2', 'SLANG', 'APPROVED')
ON CONFLICT (id_sense) DO NOTHING;

-- 5. Ejemplos de uso
INSERT INTO examples (id_example, id_sense, id_editor, sentence, source) VALUES
(1, 101, 'b1111111-0000-0000-0000-000000000002', '¿Me regalas un popote para el agua de horchata, por favor?', 'Conversación cotidiana'),
(2, 102, 'b1111111-0000-0000-0000-000000000002', 'Mi abuela siempre me apapachaba preparándome un atole caliente cuando llovía.', 'Narrativa familiar'),
(3, 103, 'b1111111-0000-0000-0000-000000000002', 'Esperamos media hora en la parada pero la guagua venía completamente repleta.', 'Prensa de La Habana'),
(4, 104, 'b1111111-0000-0000-0000-000000000002', 'Abrigaron a la guagüita con una mantita de lana para sacarla al jardín.', 'Literatura chilena'),
(5, 106, 'b1111111-0000-0000-0000-000000000002', 'Voy a coger el metro de la línea 1 para llegar a tiempo a Sol.', 'Madrid cotidiano'),
(6, 108, 'b1111111-0000-0000-0000-000000000002', 'Los domingos vamos al tianguis a comer barbacoa y comprar verdura fresca.', 'Tradición mexicana'),
(7, 109, 'b1111111-0000-0000-0000-000000000002', 'Apenas salí de la chamba y ya hay tráfico en periférico.', 'Habla urbana'),
(8, 110, 'b1111111-0000-0000-0000-000000000002', 'En octubre el viento de la tarde es perfecto para empinar el papalote en el cerro.', 'Crónica popular'),
(9, 111, 'b1111111-0000-0000-0000-000000000002', 'No te vayas sin tu itacate de mole y arroz que preparó la tía.', 'Sobremesa familiar'),
(10, 112, 'b1111111-0000-0000-0000-000000000002', 'Esos escuincles llevan toda la tarde jugando fútbol en el patio.', 'Habla coloquial')
ON CONFLICT (id_example) DO NOTHING;

-- 6. Conceptos Semánticos y Heteronimia
INSERT INTO semantic_concepts (id_concept, concept_key, description) VALUES
(1, 'drinking_straw', 'Tubo delgado de plástico o papel para sorber líquidos.'),
(2, 'infant_baby', 'Niño pequeño o recién nacido que aún no camina.'),
(3, 'public_bus', 'Vehículo automotor de gran capacidad para transporte público.')
ON CONFLICT (concept_key) DO NOTHING;

INSERT INTO concept_mappings (id_concept, id_sense) VALUES
(1, 101), -- popote (MX)
(2, 104), -- guagua (CL)
(3, 103)  -- guagua (CU)
ON CONFLICT (id_concept, id_sense) DO NOTHING;

-- 7. Decks Oficiales Iniciales (8 sentidos aprobados para cumplir el mínimo de apertura de Arena CU14)
INSERT INTO decks (id_deck, id_user, title, description, is_public, is_official) VALUES
(1, 'b1111111-0000-0000-0000-000000000001', 'Mexicanismos Indispensables', 'Vocabulario esencial y modismos de México que todo viajero o estudiante debe dominar.', true, true)
ON CONFLICT (id_deck) DO NOTHING;

INSERT INTO deck_items (id_deck, id_sense, sort_order) VALUES
(1, 101, 1), -- popote
(1, 102, 2), -- apapachar
(1, 105, 3), -- chamaco
(1, 108, 4), -- tianguis
(1, 109, 5), -- chamba
(1, 110, 6), -- papalote
(1, 111, 7), -- itacate
(1, 112, 8)  -- escuincle
ON CONFLICT (id_deck, id_sense) DO NOTHING;

-- 8. Colección Oficial Destacada (para desarrollo y pruebas en /dictionary y /collections)
INSERT INTO collections (id_collection, id_user, title, description, is_public, is_featured, is_official) VALUES
(1, 'b1111111-0000-0000-0000-000000000001', 'Rutas del Español Mexicano', 'Selección curada de mazos esenciales para explorar expresiones, modismos y raíces léxicas de México.', true, true, true)
ON CONFLICT (id_collection) DO NOTHING;

INSERT INTO collection_decks (id_collection, id_deck, sort_order) VALUES
(1, 1, 1)
ON CONFLICT (id_collection, id_deck) DO NOTHING;

-- 9. Sincronización Dinámica de Secuencias SERIAL (100% agnóstica a cambios de esquema)
DO $$
DECLARE
  rec RECORD;
  max_id BIGINT;
  has_rows BOOLEAN;
BEGIN
  FOR rec IN
    SELECT
      n.nspname AS schema_name,
      t.relname AS table_name,
      a.attname AS column_name,
      pg_get_serial_sequence(format('%I.%I', n.nspname, t.relname), a.attname) AS seq_name
    FROM pg_class t
    JOIN pg_namespace n ON n.oid = t.relnamespace
    JOIN pg_attribute a ON a.attrelid = t.oid
    WHERE n.nspname = 'public'
      AND t.relkind = 'r'
      AND a.attnum > 0
      AND NOT a.attisdropped
      AND pg_get_serial_sequence(format('%I.%I', n.nspname, t.relname), a.attname) IS NOT NULL
  LOOP
    EXECUTE format('SELECT COALESCE(MAX(%I), 1), COUNT(*) > 0 FROM %I.%I', rec.column_name, rec.schema_name, rec.table_name)
      INTO max_id, has_rows;
    PERFORM setval(rec.seq_name, max_id, has_rows);
  END LOOP;
END $$;
