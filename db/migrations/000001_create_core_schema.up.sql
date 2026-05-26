CREATE TABLE IF NOT EXISTS fichas (
    id INTEGER PRIMARY KEY AUTOINCREMENT,

    sistema TEXT NOT NULL,

    nome TEXT NOT NULL,
    jogador TEXT NOT NULL DEFAULT '',
    conceito TEXT NOT NULL DEFAULT '',
    descricao TEXT NOT NULL DEFAULT '',
    anotacoes TEXT NOT NULL DEFAULT '',

    status TEXT NOT NULL DEFAULT 'ativa',

    criado_em TEXT NOT NULL DEFAULT (datetime('now')),
    atualizado_em TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_fichas_sistema
ON fichas (sistema);

CREATE INDEX IF NOT EXISTS idx_fichas_nome
ON fichas (nome);

CREATE TABLE IF NOT EXISTS atributos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ficha_id INTEGER NOT NULL,

    codigo TEXT NOT NULL,
    nome TEXT NOT NULL,

    valor INTEGER NOT NULL DEFAULT 0,
    valor_base INTEGER NOT NULL DEFAULT 0,
    modificador INTEGER NOT NULL DEFAULT 0,

    ordem INTEGER NOT NULL DEFAULT 0,

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE,

    UNIQUE (ficha_id, codigo)
);

CREATE INDEX IF NOT EXISTS idx_atributos_ficha_id
ON atributos (ficha_id);

CREATE TABLE IF NOT EXISTS recursos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ficha_id INTEGER NOT NULL,

    codigo TEXT NOT NULL,
    nome TEXT NOT NULL,

    atual INTEGER NOT NULL DEFAULT 0,
    maximo INTEGER NOT NULL DEFAULT 0,
    minimo INTEGER NOT NULL DEFAULT 0,

    ordem INTEGER NOT NULL DEFAULT 0,

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE,

    UNIQUE (ficha_id, codigo)
);

CREATE INDEX IF NOT EXISTS idx_recursos_ficha_id
ON recursos (ficha_id);

CREATE TABLE IF NOT EXISTS pericias (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ficha_id INTEGER NOT NULL,

    codigo TEXT NOT NULL,
    nome TEXT NOT NULL,

    atributo_base TEXT NOT NULL DEFAULT '',

    valor_base INTEGER NOT NULL DEFAULT 0,
    bonus INTEGER NOT NULL DEFAULT 0,
    penalidade INTEGER NOT NULL DEFAULT 0,

    treinamento TEXT NOT NULL DEFAULT 'nenhum',

    ordem INTEGER NOT NULL DEFAULT 0,

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE,

    UNIQUE (ficha_id, codigo)
);

CREATE INDEX IF NOT EXISTS idx_pericias_ficha_id
ON pericias (ficha_id);

CREATE TABLE IF NOT EXISTS itens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ficha_id INTEGER NOT NULL,

    nome TEXT NOT NULL,
    tipo TEXT NOT NULL DEFAULT 'geral',
    descricao TEXT NOT NULL DEFAULT '',

    quantidade INTEGER NOT NULL DEFAULT 1,
    peso REAL NOT NULL DEFAULT 0,

    equipado INTEGER NOT NULL DEFAULT 0 CHECK (equipado IN (0, 1)),

    dano TEXT NOT NULL DEFAULT '',
    alcance TEXT NOT NULL DEFAULT '',
    categoria TEXT NOT NULL DEFAULT '',
    espacos INTEGER NOT NULL DEFAULT 0,
    preco INTEGER NOT NULL DEFAULT 0,

    ordem INTEGER NOT NULL DEFAULT 0,

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_itens_ficha_id
ON itens (ficha_id);

CREATE TABLE IF NOT EXISTS habilidades (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ficha_id INTEGER NOT NULL,

    nome TEXT NOT NULL,
    tipo TEXT NOT NULL DEFAULT 'geral',
    descricao TEXT NOT NULL DEFAULT '',

    fonte TEXT NOT NULL DEFAULT '',
    custo TEXT NOT NULL DEFAULT '',

    ativa INTEGER NOT NULL DEFAULT 1 CHECK (ativa IN (0, 1)),

    ordem INTEGER NOT NULL DEFAULT 0,

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_habilidades_ficha_id
ON habilidades (ficha_id);

CREATE TABLE IF NOT EXISTS magias (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ficha_id INTEGER NOT NULL,

    nome TEXT NOT NULL,
    tipo TEXT NOT NULL DEFAULT 'magia',
    descricao TEXT NOT NULL DEFAULT '',

    circulo_ou_nivel INTEGER NOT NULL DEFAULT 0,

    elemento TEXT NOT NULL DEFAULT '',
    escola TEXT NOT NULL DEFAULT '',

    custo TEXT NOT NULL DEFAULT '',
    execucao TEXT NOT NULL DEFAULT '',
    alcance TEXT NOT NULL DEFAULT '',
    alvo TEXT NOT NULL DEFAULT '',
    duracao TEXT NOT NULL DEFAULT '',
    resistencia TEXT NOT NULL DEFAULT '',

    ordem INTEGER NOT NULL DEFAULT 0,

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_magias_ficha_id
ON magias (ficha_id);

CREATE TABLE IF NOT EXISTS ordem_paranormal_fichas (
    ficha_id INTEGER PRIMARY KEY,

    origem TEXT NOT NULL DEFAULT '',
    classe TEXT NOT NULL DEFAULT '',
    trilha TEXT NOT NULL DEFAULT '',

    nex INTEGER NOT NULL DEFAULT 5,
    patente TEXT NOT NULL DEFAULT '',

    defesa INTEGER NOT NULL DEFAULT 0,
    deslocamento INTEGER NOT NULL DEFAULT 9,

    protecao TEXT NOT NULL DEFAULT '',

    limite_pe_por_rodada INTEGER NOT NULL DEFAULT 1,

    elemento_afinidade TEXT NOT NULL DEFAULT '',
    exposicao_paranormal_descricao TEXT NOT NULL DEFAULT '',

    FOREIGN KEY (ficha_id)
        REFERENCES fichas(id)
        ON DELETE CASCADE
);

CREATE TRIGGER IF NOT EXISTS trg_fichas_atualizado_em
AFTER UPDATE ON fichas
FOR EACH ROW
WHEN NEW.atualizado_em = OLD.atualizado_em
BEGIN
    UPDATE fichas
    SET atualizado_em = datetime('now')
    WHERE id = NEW.id;
END;