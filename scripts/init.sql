-- Script de inicialização para desenvolvimento/teste
-- Cria a tabela event_entity se não existir

CREATE TABLE IF NOT EXISTS public.event_entity
(
    id           varchar(36) not null
        constraint constraint_4
            primary key,
    client_id    varchar(255),
    details_json varchar(2550),
    error        varchar(255),
    ip_address   varchar(255),
    realm_id     varchar(255),
    session_id   varchar(255),
    event_time   bigint,
    type         varchar(255),
    user_id      varchar(255)
);

-- Cria os índices
CREATE INDEX IF NOT EXISTS idx_event_time
    ON public.event_entity (realm_id, event_time);

CREATE INDEX IF NOT EXISTS idx_1752549797_id
    ON public.event_entity (user_id, type, event_time);

CREATE INDEX IF NOT EXISTS idx_1752549923_id
    ON public.event_entity (ip_address, realm_id, client_id);

CREATE INDEX IF NOT EXISTS idx_event_login_time
    ON public.event_entity (event_time)
    WHERE ((type)::text = 'LOGIN'::text);

-- Insere dados de exemplo para teste
INSERT INTO public.event_entity (id, client_id, details_json, error, ip_address, realm_id, session_id, event_time, type, user_id) VALUES
('ed6811d2-b6f6-4901-8779-135daef53d59', 'agilize-legacy-client', '{"auth_method":"openid-connect","auth_type":"code","response_type":"code","redirect_uri":"https://app.agilize.com.br/#/impostos","consent":"no_consent_required","code_id":"72210ec2-ca85-445d-84db-5d3792f09bb4","response_mode":"fragment","username":"39405315000154"}', null, '177.50.195.217', 'AgilizeAPPs', '72210ec2-ca85-445d-84db-5d3792f09bb4', 1739877210958, 'LOGIN', '4154e442-3f1e-4384-8b02-0f72409da6a9'),
('d4373642-95c1-42e2-bc45-e3006e5b3a8e', 'agilize-legacy-client', '{"token_id":"dc92a0ed-f08d-4500-916b-d88588aa4707","grant_type":"authorization_code","refresh_token_type":"Refresh","scope":"openid workforce-attributes profile tenant roles email","refresh_token_id":"6b9eb94b-46b8-4f75-88be-3d7d76a833ba","code_id":"72210ec2-ca85-445d-84db-5d3792f09bb4","client_auth_method":"client-secret"}', null, '177.50.195.217', 'AgilizeAPPs', '72210ec2-ca85-445d-84db-5d3792f09bb4', 1739877212073, 'CODE_TO_TOKEN', '4154e442-3f1e-4384-8b02-0f72409da6a9'),
('53add2d5-0350-46c7-8298-c7034dc62195', null, null, 'invalid_code', '179.131.207.72', 'AgilizeAPPs', null, 1739877285673, 'LOGIN_ERROR', null)
ON CONFLICT (id) DO NOTHING;
