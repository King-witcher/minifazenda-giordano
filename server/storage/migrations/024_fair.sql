-- As encomendas e o registro de ajuda são preenchidos pelo domínio na primeira leitura.
ALTER TABLE farms
    ADD COLUMN orders jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(orders) = 'object'),
    ADD COLUMN help jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(help) = 'object');

-- Construções e decorações repetidas ficavam empilhadas em uma única peça. O inventário
-- já conta todas as unidades, então reduzir a pilha libera as demais para serem colocadas.
UPDATE farms AS f
SET objects = (
    SELECT jsonb_agg(
        CASE WHEN obj->>'kind' IN ('poco','galinheiro','moinho','celeiro','cabana','curral','estabulo',
                                   'oficina','cerca','feno','fogueira','lagoa')
             THEN jsonb_set(obj, '{quantity}', '1') ELSE obj END ORDER BY ord)
    FROM jsonb_array_elements(f.objects) WITH ORDINALITY AS entries(obj, ord)
)
WHERE EXISTS (
    SELECT FROM jsonb_array_elements(f.objects) AS entry(obj)
    WHERE (obj->>'quantity')::bigint > 1
      AND obj->>'kind' IN ('poco','galinheiro','moinho','celeiro','cabana','curral','estabulo',
                           'oficina','cerca','feno','fogueira','lagoa')
);
