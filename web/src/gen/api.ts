// Gegenereerd door DevTeam2 uit de Go-typen en spec.yaml. NIET MET DE HAND WIJZIGEN.
import { request } from "./http";
export { ApiError, getToken, setToken, clearToken } from "./http";

export namespace audit {
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface AuditEvent {
    id: string;
    tenant_id: string;
    actor: string;
    action: string;
    entity: string;
    entity_id: string;
    occurred_at: string;
    request_id: string;
    ip: string;
    detail: string;
  }
  export interface CreateEventRequest {
    Body: audit.AuditEventInput;
  }
  export interface ListEventsRequest {
    Limit: number;
    After: string;
    Actor: string;
    Action: string;
    Entity: string;
    EntityID: string;
    From: string;
    Tot: string;
  }
  export interface ReplaceEventRequest {
    ID: string;
  }
  export interface PatchEventRequest {
    ID: string;
  }
  export interface DeleteEventRequest {
    ID: string;
  }
  export interface FieldDelta {
    field: string;
    old: unknown;
    new: unknown;
    changed: boolean;
  }
  export interface HistoryEntry extends audit.FieldDelta {
    id: string;
    actor: string;
    occurred_at: string;
  }
  export interface HistoryPage {
    items: audit.HistoryEntry[];
    next: string;
  }
  export interface HistoryQuery {
    Entity: string;
    EntityID: string;
    After: string;
    Limit: number;
  }
  export interface AuditEventInput {
    action: string;
    entity: string;
    entity_id: string;
    detail: string;
  }
  export interface EventQuery {
    Limit: number;
    After: string;
    Actor: string;
    Action: string;
    Entity: string;
    EntityID: string;
    From: string;
    To: string;
  }
  export interface EventPage {
    items: audit.AuditEvent[];
    next: string;
  }
  /** POST /api/v1/audit/events — Legt een auditregel vast. Stappen: (1) fields = ValidateEventInput(req.Body); bij fouten return
FieldError{Fields: fields} (400 met uitleg per veld, bv. "action: is required"). (2) e = BuildEvent(ctx, who,
env.Now(), req.Body) (logger.go; zet id, tenant, actor, tijdstip, request_id en ip uit de cont… */
  export function createEvent(a: { body: audit.AuditEventInput }): Promise<audit.AuditEvent> {
    return request<audit.AuditEvent>("POST", `/api/v1/audit/events`, {  }, a.body);
  }
  /** GET /api/v1/audit/events — Bladert door de auditregels van de EIGEN tenant, nieuwste eerst. Stappen: (1) q, fields =
ValidateEventQuery(req.Limit, req.After, req.Actor, req.Action, req.Entity, req.EntityID, req.From, req.Tot); bij
fouten return FieldError{Fields: fields}. (2) tenant = TenantOf(ctx, who) (scope.go). (3) items,… */
  export function listEvents(a: { limit?: number; after?: string; actor?: string; action?: string; entity?: string; entity_id?: string; from?: string; tot?: string }): Promise<audit.EventPage> {
    return request<audit.EventPage>("GET", `/api/v1/audit/events`, { limit: a.limit, after: a.after, actor: a.actor, action: a.action, entity: a.entity, entity_id: a.entity_id, from: a.from, tot: a.tot });
  }
  /** PUT /api/v1/audit/events/{id} — Auditregels zijn onveranderlijk. Geef altijd ErrMethodNotAllowed (405). */
  export function replaceEvent(a: { id: string }): Promise<void> {
    return request<void>("PUT", `/api/v1/audit/events/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** PATCH /api/v1/audit/events/{id} — Auditregels zijn onveranderlijk. Geef altijd ErrMethodNotAllowed (405). */
  export function patchEvent(a: { id: string }): Promise<void> {
    return request<void>("PATCH", `/api/v1/audit/events/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** DELETE /api/v1/audit/events/{id} — Auditregels worden niet verwijderd via de API. Geef altijd ErrMethodNotAllowed (405). */
  export function deleteEvent(a: { id: string }): Promise<void> {
    return request<void>("DELETE", `/api/v1/audit/events/${encodeURIComponent(String(a.id))}`, {  });
  }
}

export namespace auth {
  export interface User {
    id: number;
    tenant_id: number;
    username: string;
    email: string;
    password_hash: string;
    role: string;
    blocked: boolean;
    created_at: string;
  }
  export interface ApiKey {
    id: number;
    tenant_id: number;
    user_id: number;
    name: string;
    prefix: string;
    key_hash: string;
    revoked: boolean;
    created_at: string;
  }
  export interface LoginRequest {
    Body: auth.LoginInput;
  }
  export interface MeRequest {

  }
  export interface LogoutRequest {

  }
  export interface ChangePasswordRequest {
    Body: auth.ChangePasswordInput;
  }
  export interface ListUsersRequest {
    Limit: number;
    Offset: number;
    Role: string;
    Q: string;
  }
  export interface CreateUserRequest {
    Body: auth.CreateUserInput;
  }
  export interface GetUserRequest {
    ID: number;
  }
  export interface UpdateUserRequest {
    ID: number;
    Body: auth.UpdateUserInput;
  }
  export interface DeleteUserRequest {
    ID: number;
  }
  export interface CreateApiKeyRequest {
    ID: number;
    Body: auth.CreateApiKeyInput;
  }
  export interface ListApiKeysRequest {
    ID: number;
  }
  export interface RevokeApiKeyRequest {
    ID: number;
    KeyId: number;
  }
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface TenantScope {
    Store: unknown;
    TenantID: number;
  }
  export interface LoginInput {
    username: string;
    password: string;
  }
  export interface LoginResult {
    token: string;
    expires_in: number;
    role: string;
    tenant_id: number;
  }
  export interface CurrentUser {
    id: number;
    username: string;
    role: string;
    tenant_id: number;
  }
  export interface CreateUserInput {
    username: string;
    email: string;
    password: string;
    role: string;
  }
  export interface UpdateUserInput {
    email?: string | null;
    role?: string | null;
    active?: boolean | null;
  }
  export interface UserView {
    id: number;
    tenant_id: number;
    username: string;
    email: string;
    role: string;
    blocked: boolean;
    created_at: string;
  }
  export interface UserPage {
    items: auth.UserView[];
    total: number;
    limit: number;
    offset: number;
  }
  export interface ChangePasswordInput {
    current_password: string;
    new_password: string;
  }
  export interface SeedAccount {
    Username: string;
    Password: string;
    Role: string;
  }
  export interface SeedConfig {
    ExplicitAdmin: boolean;
    BootstrapUser: string;
    BootstrapPassword: string;
    TestAccounts: string;
    TokenTTLSeconds: string;
  }
  export interface CreateApiKeyInput {
    name: string;
  }
  export interface ApiKeyView {
    id: number;
    user_id: number;
    name: string;
    prefix: string;
    revoked: boolean;
    status: string;
    created_at: string;
  }
  export interface ApiKeyCreated extends auth.ApiKeyView {
    secret: string;
  }
  /** POST /api/v1/auth/login — Logt in. Stappen: (1) ValidateLogin(req.Body); bij fouten return
fmt.Errorf("%w: %s", ErrValidation, FormatFieldErrors(fields)). (2) username = NormalizeUsername(req.Body.Username).
(3) user, err = lookupForLogin(ctx, env, username) (login_scope.go; zoekt binnen de tenant van het request als Host of… */
  export function login(a: { body: auth.LoginInput }): Promise<auth.LoginResult> {
    return request<auth.LoginResult>("POST", `/api/v1/auth/login`, {  }, a.body);
  }
  /** GET /api/v1/auth/me — Geeft de ingelogde gebruiker: haal met who.ID de User uit env.Store.GetUser (ErrNotFound als hij niet meer bestaat)
en geef CurrentUser{ID, Username, Role, TenantID}. */
  export function me(a: Record<string, never> = {}): Promise<auth.CurrentUser> {
    return request<auth.CurrentUser>("GET", `/api/v1/auth/me`, {  });
  }
  /** POST /api/v1/auth/logout — Beëindigt de sessie: platform.DeleteSession(ctx, env.Deps.KV, who.Token). Een token dat al weg is, is geen fout.
Daarna geeft elke aanroep met dit token 401. */
  export function logout(a: Record<string, never> = {}): Promise<void> {
    return request<void>("POST", `/api/v1/auth/logout`, {  });
  }
  /** POST /api/v1/auth/password — Wijzigt het eigen wachtwoord van de ingelogde gebruiker (admin én user). Stappen: (1) fields =
ValidatePasswordChange(req.Body); bij fouten return FieldError{Fields: fields} (die geeft 400 met "new_password: ..." in
het antwoord). (2) user via env.Store.GetUser(ctx, who.ID); ErrNotFound blijft ErrNo… */
  export function changePassword(a: { body: auth.ChangePasswordInput }): Promise<void> {
    return request<void>("POST", `/api/v1/auth/password`, {  }, a.body);
  }
  /** GET /api/v1/users — Pagina van gebruikers van de eigen tenant, alleen voor admin (de middleware geeft anderen 403). Stappen: (1) limit,
offset, fields = ValidatePaging(req.Limit, req.Offset); daarna ValidateRoleFilter(req.Role) en zet een niet-lege melding
in fields["role"]; bij fouten return FieldError{Fields: fields}… */
  export function listUsers(a: { limit?: number; offset?: number; role?: string; q?: string }): Promise<auth.UserPage> {
    return request<auth.UserPage>("GET", `/api/v1/users`, { limit: a.limit, offset: a.offset, role: a.role, q: a.q });
  }
  /** POST /api/v1/users — Maakt een gebruiker aan in de eigen tenant, alleen voor admin (de middleware geeft anderen 403). Een platformadmin
met X-Tenant maakt hem aan in die tenant (ScopeFor regelt dat). Stappen: (1) fields =
ValidateNewUser(req.Body); bij fouten return FieldError{Fields: fields} (400, per veld). (2) userna… */
  export function createUser(a: { body: auth.CreateUserInput }): Promise<auth.UserView> {
    return request<auth.UserView>("POST", `/api/v1/users`, {  }, a.body);
  }
  /** GET /api/v1/users/{id} — Haalt één gebruiker van de eigen tenant op, alleen voor admin. scope = ScopeFor(ctx, env.Store, who);
user, err = scope.Get(ctx, req.ID) (een gebruiker van een andere tenant geeft ErrNotFound, dus 404); geef
ToUserView(user). */
  export function getUser(a: { id: number }): Promise<auth.UserView> {
    return request<auth.UserView>("GET", `/api/v1/users/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** PATCH /api/v1/users/{id} — Wijzigt email, role en/of active van een gebruiker van de eigen tenant, alleen admin. Stappen: (1) scope =
ScopeFor(ctx, env.Store, who); user, err = scope.Get(ctx, req.ID) (andere tenant of onbekend -> ErrNotFound).
(2) fields = ValidateUserUpdate(req.Body); bij fouten return FieldError{Fields: fie… */
  export function updateUser(a: { id: number; body: auth.UpdateUserInput }): Promise<auth.UserView> {
    return request<auth.UserView>("PATCH", `/api/v1/users/${encodeURIComponent(String(a.id))}`, {  }, a.body);
  }
  /** DELETE /api/v1/users/{id} — Verwijdert een gebruiker van de eigen tenant, alleen admin. Stappen: (1) scope = ScopeFor(ctx, env.Store, who);
user, err = scope.Get(ctx, req.ID) (andere tenant of onbekend -> ErrNotFound). (2) admins = scope.List(ctx,
RoleAdmin); WouldRemoveLastAdmin(admins, user, User{}) -> ErrLastAdmin. (3) env.… */
  export function deleteUser(a: { id: number }): Promise<void> {
    return request<void>("DELETE", `/api/v1/users/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** POST /api/v1/users/{id}/api-keys — Maakt een API-sleutel voor een gebruiker van de eigen tenant. Stappen: (1) scope = ScopeFor(ctx, env.Store, who);
user, err = scope.Get(ctx, req.ID) (ErrNotFound blijft). (2) name = strings.TrimSpace(req.Body.Name); msg =
ValidateKeyName(name); niet leeg -> return FieldError{Fields: map[string]strin… */
  export function createApiKey(a: { id: number; body: auth.CreateApiKeyInput }): Promise<auth.ApiKeyCreated> {
    return request<auth.ApiKeyCreated>("POST", `/api/v1/users/${encodeURIComponent(String(a.id))}/api-keys`, {  }, a.body);
  }
  /** GET /api/v1/users/{id}/api-keys — Lijst de sleutels van een gebruiker van de eigen tenant. scope.Get(ctx, req.ID) (ErrNotFound blijft);
keys = env.Store.ListApiKeysByUser(ctx, req.ID); geef ToKeyView per sleutel in volgorde, nooit nil (lege lijst).
Nooit hash of geheim. */
  export function listApiKeys(a: { id: number }): Promise<auth.ApiKeyView[]> {
    return request<auth.ApiKeyView[]>("GET", `/api/v1/users/${encodeURIComponent(String(a.id))}/api-keys`, {  });
  }
  /** DELETE /api/v1/users/{id}/api-keys/{keyId} — Trekt een sleutel in (blijft in de lijst met status "revoked"). scope.Get(ctx, req.ID) (ErrNotFound blijft);
k, err = env.Store.GetApiKey(ctx, <keyId uit req; het veld heet KeyId of KeyID, zie gen_types.go>); k.UserID != req.ID
-> ErrNotFound. Zet k.Revoked = true en env.Store.UpdateApiKey(ctx, &k).… */
  export function revokeApiKey(a: { id: number; keyId: number }): Promise<void> {
    return request<void>("DELETE", `/api/v1/users/${encodeURIComponent(String(a.id))}/api-keys/${encodeURIComponent(String(a.keyId))}`, {  });
  }
}

export namespace dbclusters {
  export interface Cluster {
    id: number;
    tenant_id: number;
    name: string;
    name_lower: string;
    version: string;
    node_count: number;
    replication_factor: number;
    status: string;
    owner_token: string;
    database_name: string;
    db_user: string;
    password_cipher: string;
    created_at: string;
    updated_at: string;
  }
  export interface Node {
    id: number;
    cluster_id: number;
    seq: number;
    proxmox_node: string;
    container_id: number;
    ip: string;
    vcpu: number;
    memory_mb: number;
    disk_gb: number;
    status: string;
    created_at: string;
  }
  export interface ListClustersRequest {
    Limit: number;
    After: number;
  }
  export interface GetClusterRequest {
    ID: number;
  }
  export interface StartClusterRequest {
    ID: number;
  }
  export interface StopClusterRequest {
    ID: number;
  }
  export interface DeleteClusterRequest {
    ID: number;
  }
  export interface StartNodeRequest {
    ID: number;
    Node: number;
  }
  export interface StopNodeRequest {
    ID: number;
    Node: number;
  }
  export interface CreateClusterDatabaseRequest {
    ID: number;
    Body: dbclusters.CreateDatabaseInput;
  }
  export interface PctPower {

  }
  export interface PGXAdmin {

  }
  export interface Runtime {
    Hosts: unknown;
    HostsRT: hosts.Runtime;
    Power: unknown;
    SQL: unknown;
    Rand: unknown;
  }
  export interface ClusterView {
    id: number;
    name: string;
    version: string;
    nodeCount: number;
    replicationFactor: number;
    status: string;
    owner: string;
    database: string;
    user: string;
    createdAt: string;
  }
  export interface NodeView {
    id: number;
    seq: number;
    proxmoxNode: string;
    containerId: number;
    ip: string;
    vcpu: number;
    memoryMb: number;
    diskGb: number;
    status: string;
  }
  export interface ClusterPage {
    items: dbclusters.ClusterView[];
    next: string;
  }
  export interface ClusterDetail extends dbclusters.ClusterView {
    nodes: dbclusters.NodeView[];
  }
  export interface LifecycleResult {
    clusterId: number;
    status: string;
  }
  export interface NodeLifecycleResult {
    clusterId: number;
    nodeId: number;
    nodeStatus: string;
    clusterStatus: string;
  }
  export interface CreateDatabaseInput {
    database: string;
    user: string;
  }
  export interface DatabaseCredentials {
    database: string;
    user: string;
    password: string;
    host: string;
    port: number;
  }
  /** GET /api/v1/databases/clusters — Keyset-lijst van de clusters van de eigen tenant, geen totaal. list, err := env.Store.ListClustersByTenant(ctx, who.TenantID) (staat op ID oplopend; fout ongewijzigd teruggeven). Geef PageOf(list, req.After, ClampLimit(req.Limit)). Items is nooit nil. Geen wachtwoordgegevens in het antwoord. */
  export function listClusters(a: { limit?: number; after?: number }): Promise<dbclusters.ClusterPage> {
    return request<dbclusters.ClusterPage>("GET", `/api/v1/databases/clusters`, { limit: a.limit, after: a.after });
  }
  /** GET /api/v1/databases/clusters/{id} — Details van een cluster van de eigen tenant. c, err := env.Store.GetCluster(ctx, req.ID) (ErrNotFound doorgeven). Hoort c.TenantID niet bij who.TenantID: ErrNotFound (nooit verklappen dat hij bij een andere tenant bestaat). nodes, err := env.Store.ListNodesByCluster(ctx, c.ID). Geef ClusterDetail{Cl… */
  export function getCluster(a: { id: number }): Promise<dbclusters.ClusterDetail> {
    return request<dbclusters.ClusterDetail>("GET", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** POST /api/v1/databases/clusters/{id}/start — Start alle nodes van een cluster van de eigen tenant. c, err := ownCluster(ctx, env, who, req.ID) (fout ongewijzigd teruggeven); rt, err := needRuntime(ctx); return changePower(ctx, env, rt, c, OpStart). */
  export function startCluster(a: { id: number }): Promise<dbclusters.LifecycleResult> {
    return request<dbclusters.LifecycleResult>("POST", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/start`, {  });
  }
  /** POST /api/v1/databases/clusters/{id}/stop — Stopt alle nodes van een cluster van de eigen tenant. c, err := ownCluster(ctx, env, who, req.ID) (fout ongewijzigd teruggeven); rt, err := needRuntime(ctx); return changePower(ctx, env, rt, c, OpStop). */
  export function stopCluster(a: { id: number }): Promise<dbclusters.LifecycleResult> {
    return request<dbclusters.LifecycleResult>("POST", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/stop`, {  });
  }
  /** DELETE /api/v1/databases/clusters/{id} — Verwijdert een cluster van de eigen tenant met zijn containers. c, err := ownCluster(ctx, env, who, req.ID) (fout ongewijzigd teruggeven); rt, err := needRuntime(ctx); return removeCluster(ctx, env, rt, c). */
  export function deleteCluster(a: { id: number }): Promise<void> {
    return request<void>("DELETE", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** POST /api/v1/databases/clusters/{id}/nodes/{node}/start — Start één node van een cluster van de eigen tenant. c, err := ownCluster(ctx, env, who, req.ID) (fout ongewijzigd teruggeven); rt, err := needRuntime(ctx); return changeNodePower(ctx, env, rt, c, req.Node, OpStart). */
  export function startNode(a: { id: number; node: number }): Promise<dbclusters.NodeLifecycleResult> {
    return request<dbclusters.NodeLifecycleResult>("POST", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/nodes/${encodeURIComponent(String(a.node))}/start`, {  });
  }
  /** POST /api/v1/databases/clusters/{id}/nodes/{node}/stop — Stopt één node van een cluster van de eigen tenant. c, err := ownCluster(ctx, env, who, req.ID) (fout ongewijzigd teruggeven); rt, err := needRuntime(ctx); return changeNodePower(ctx, env, rt, c, req.Node, OpStop). */
  export function stopNode(a: { id: number; node: number }): Promise<dbclusters.NodeLifecycleResult> {
    return request<dbclusters.NodeLifecycleResult>("POST", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/nodes/${encodeURIComponent(String(a.node))}/stop`, {  });
  }
  /** POST /api/v1/databases/clusters/{id}/databases — Maakt een database met eigenaar aan op een cluster van de eigen tenant. c, err := ownCluster(ctx, env, who, req.ID) (fout ongewijzigd teruggeven); rt, err := needRuntime(ctx); return provisionDatabase(ctx, env, rt, c, req.Body). Het wachtwoord staat alleen in het antwoord. */
  export function createClusterDatabase(a: { id: number; body: dbclusters.CreateDatabaseInput }): Promise<dbclusters.DatabaseCredentials> {
    return request<dbclusters.DatabaseCredentials>("POST", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/databases`, {  }, a.body);
  }
}

export namespace dbhealth {
  export interface Sample {
    id: number;
    tenant_id: number;
    cluster_id: number;
    node_id: number;
    bucket: string;
    sampled_at: string;
    node_status: string;
    master_role: string;
    cpu_pct: number;
    mem_used: number;
    mem_max: number;
    disk_used: number;
    disk_max: number;
    tablet_leaders: number;
    tablets: number;
  }
  export interface NodeMark {
    id: number;
    tenant_id: number;
    cluster_id: number;
    node_id: number;
    node_status: string;
    updated_at: string;
  }
  export interface GetClusterHealthRequest {
    ID: number;
  }
  export interface GetClusterTrendRequest {
    ID: number;
    Node: string;
    After: string;
  }
  export interface CoreHosts {
    Store: unknown;
    RT: hosts.Runtime;
  }
  export interface HTTPGetter {
    Client?: unknown | null;
  }
  export interface OutboxEmitter {
    Now: unknown;
  }
  export interface StatusSource {
    Env: unknown;
    RT: dbhealth.Runtime;
  }
  export interface Runtime {
    Clusters: unknown;
    Hosts: unknown;
    HTTP: unknown;
    Emit: unknown;
    Timeout: number;
  }
  export interface Collector {
    Env: unknown;
    RT: dbhealth.Runtime;
  }
  export interface TserverStat {
    Alive: boolean;
    Leaders: number;
  }
  export interface MasterView {
    Reachable: boolean;
    Stats: Record<string, dbhealth.TserverStat>;
    Roles: Record<string, string>;
  }
  export interface NodeProbe {
    Container: hosts.Container;
    PVEErr: boolean;
    Tablets: number;
  }
  export interface SampleInput {
    TenantID: number;
    ClusterID: number;
    NodeID: number;
    At: string;
    State: string;
    Role: string;
    Container: hosts.Container;
    Leaders: number;
    Tablets: number;
  }
  export interface NodeHealth {
    nodeId: number;
    seq: number;
    ip: string;
    proxmoxNode: string;
    containerId: number;
    status: string;
    masterRole: string;
    cpuPercent: number;
    memUsed: number;
    memFree: number;
    memTotal: number;
    diskUsed: number;
    diskFree: number;
    diskTotal: number;
    tabletLeaders: number;
    tablets: number;
    sampledAt: string;
  }
  export interface ClusterHealth {
    clusterId: number;
    status: string;
    nodes: dbhealth.NodeHealth[];
    sampledAt: string;
  }
  export interface TrendPoint {
    nodeId: number;
    at: string;
    status: string;
    cpuPercent: number;
    memUsed: number;
    memTotal: number;
    diskUsed: number;
    diskTotal: number;
    tabletLeaders: number;
  }
  export interface TrendPage {
    items: dbhealth.TrendPoint[];
    next: string;
  }
  export interface NodeBrief {
    nodeId: number;
    seq: number;
    status: string;
  }
  export interface ClusterStatus {
    id: number;
    name: string;
    status: string;
    nodes: dbhealth.NodeBrief[];
  }
  export interface StatusChange {
    Tenant: string;
    ClusterID: number;
    ClusterName: string;
    NodeID: number;
    NodeSeq: number;
    Scope: string;
    Old: string;
    New: string;
    At: string;
  }
  export interface ChangeData {
    tenant: string;
    clusterId: number;
    cluster: string;
    nodeId: number;
    node: number;
    scope: string;
    oldStatus: string;
    newStatus: string;
    at: string;
  }
  /** GET /api/v1/databases/clusters/{id}/health — Laatste meting per node van een cluster van de eigen tenant. (1) rt, err := needRuntime(ctx); cl, err :=
ownCluster(ctx, rt, who, req.ID) (runtime.go; andere tenant of onbekend = ErrNotFound; fout ongewijzigd teruggeven).
(2) nodes, err := rt.Clusters.ListNodesByCluster(ctx, cl.ID) (staat op Seq). (… */
  export function getClusterHealth(a: { id: number }): Promise<dbhealth.ClusterHealth> {
    return request<dbhealth.ClusterHealth>("GET", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/health`, {  });
  }
  /** GET /api/v1/databases/clusters/{id}/health/trend — Trend van de laatste 24 uur, één uurbucket per pagina. Cluster ophalen en tenant controleren zoals GetClusterHealth
(ErrNotFound). now := env.Now(); cutoff := now.Add(-Retention); b, err := TrendStart(req.After, now) (fout ongewijzigd:
ErrInvalidCursor). last := BucketOf(now). Herhaal hoogstens MaxT… */
  export function getClusterTrend(a: { id: number; node?: string; after?: string }): Promise<dbhealth.TrendPage> {
    return request<dbhealth.TrendPage>("GET", `/api/v1/databases/clusters/${encodeURIComponent(String(a.id))}/health/trend`, { node: a.node, after: a.after });
  }
}

export namespace dbinstall {
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface FakeContainers {
    Created: dbinstall.ContainerSpec[];
    Actions: string[];
    Waited: string[];
    CreateErr: unknown;
  }
  export interface FakeFetcher {

  }
  export interface FakeGetter {
    Hosts: string[];
    Err: unknown;
  }
  export interface FakeSQL {
    Execs: string[];
    Err: unknown;
  }
  export interface InstallJob {
    id: number;
    tenant_id: number;
    host_id: number;
    cluster_id: number;
    operation_id: string;
    idem_key: string;
    name_lower: string;
    storage: string;
    bridge: string;
    gateway: string;
    ips: string;
    base_vmid: number;
    created_at: string;
  }
  export interface CreateClusterRequest {
    Body: dbinstall.ClusterInput;
  }
  export interface CleanupOperationRequest {
    ID: string;
  }
  export interface KeepOperationRequest {
    ID: string;
  }
  export interface ProxmoxContainers {
    Client?: unknown | null;
  }
  export interface HTTPGetter {
    Client?: unknown | null;
  }
  export interface PGXAdmin {

  }
  export interface Release {
    URL: string;
    SHA256URL: string;
  }
  export interface HTTPFetcher {
    Client?: unknown | null;
    Releases: Record<string, dbinstall.Release>;
  }
  export interface Runtime {
    Jobs: unknown;
    Hosts: unknown;
    HostsRT: hosts.Runtime;
    Clusters: unknown;
    Ops: unknown;
    Containers: unknown;
    Exec: unknown;
    Fetcher: unknown;
    HTTP: unknown;
    SQL: unknown;
    Sealer: unknown;
    Go: unknown;
    Sleep: unknown;
    WorkDir: string;
    Versions: string[];
    Timeout: number;
    Wait: number;
    Interval: number;
    StepsHook: unknown;
    Getenv: unknown;
  }
  export interface Params extends dbinstall.Runtime {
    Conn: hosts.Conn;
    Job: dbinstall.InstallJob;
    ClusterID: number;
    Template: string;
  }
  export interface Catalog {
    RT: dbinstall.Runtime;
  }
  export interface KeySealer {
    Key: string;
  }
  export interface SSHContainers extends dbinstall.ProxmoxContainers {
    PublicKey: string;
  }
  export interface IPResolver {
    PC?: dbinstall.ProxmoxContainers | null;
    Sleep: unknown;
  }
  export interface ClusterInput {
    host: number;
    naam: string;
    nodes: number;
    version: string;
    idempotency_key: string;
    storage: string;
    bridge: string;
    gateway: string;
    ips: string[];
    vcpu: number;
    memory_mb: number;
    disk_gb: number;
    database: string;
    user: string;
    base_vmid: number;
  }
  export interface InstallStarted {
    id: string;
    cluster_id: number;
    status: string;
    bestaand: boolean;
  }
  export interface OperationOutcome {
    id: string;
    cluster_id: number;
    status: string;
    reason: string;
  }
  export interface NodePlanItem {
    Seq: number;
    Hostname: string;
    VMID: number;
    IP: string;
  }
  export interface TemplateChoice {
    VolID: string;
    Download: boolean;
    Storage: string;
    File: string;
  }
  export interface ContainerSpec {
    VMID: number;
    Hostname: string;
    Template: string;
    Storage: string;
    Bridge: string;
    IP: string;
    Gateway: string;
    VCPU: number;
    MemoryMB: number;
    DiskGB: number;
  }
  /** POST /api/v1/databases/clusters — Vraagt een YugabyteDB-cluster aan op een geregistreerde Core-host, alleen admin. Gebruikt rt.Jobs (NIET env.Store: dat is
dezelfde opslag die de catalogus leest). Stappen: (1) rt, err := needRuntime(ctx) (runtime.go); fout teruggeven.
(2) in, fields := PrepareInput(req.Body); is fields["version"] no… */
  export function createCluster(a: { body: dbinstall.ClusterInput }): Promise<dbinstall.InstallStarted> {
    return request<dbinstall.InstallStarted>("POST", `/api/v1/databases/clusters`, {  }, a.body);
  }
  /** POST /api/v1/databases/operations/{id}/cleanup — Ruimt een MISLUKTE installatie op, alleen admin. Stappen: (1) rt, err := needRuntime(ctx). (2) op, err :=
rt.Ops.GetOperation(ctx, req.ID); is de operatie van een andere tenant (!operations.OwnedBy(op, who.TenantID)) of onbekend:
ErrNotFound. Is op.Type != OpTypeInstall of op.Status != operations.Op… */
  export function cleanupOperation(a: { id: string }): Promise<dbinstall.OperationOutcome> {
    return request<dbinstall.OperationOutcome>("POST", `/api/v1/databases/operations/${encodeURIComponent(String(a.id))}/cleanup`, {  });
  }
  /** POST /api/v1/databases/operations/{id}/keep — Kiest 'bewaren' bij een mislukte installatie, alleen admin: de containers blijven staan en de operatie blijft FAILED.
(1) rt, err := needRuntime(ctx). (2) op, err := rt.Ops.GetOperation(ctx, req.ID); andere tenant of onbekend: ErrNotFound; Type
!= OpTypeInstall of Status != operations.OpFailed: ErrI… */
  export function keepOperation(a: { id: string }): Promise<dbinstall.OperationOutcome> {
    return request<dbinstall.OperationOutcome>("POST", `/api/v1/databases/operations/${encodeURIComponent(String(a.id))}/keep`, {  });
  }
}

export namespace dbpct {
  export interface SystemRunner {
    Bin: string;
  }
  export interface Call {
    Conn: hosts.Conn;
    Args: string[];
  }
  export interface FakeRunner {
    Calls: dbpct.Call[];
    Out: string;
    Exit: number;
    Err: unknown;
  }
  export interface Executor {
    Runner: unknown;
    MaxOutput: number;
    Log: unknown;
  }
  export interface ExecCommandRequest {
    ID: number;
    Vmid: string;
    Body: dbpct.ExecInput;
  }
  export interface Runtime {
    Hosts: unknown;
    HostsRT: hosts.Runtime;
    Exec?: dbpct.Executor | null;
  }
  export interface SSHIdentity {
    Signer: unknown;
    PublicLine: string;
  }
  export interface SSHRunner {
    Signer: unknown;
    Resolve: unknown;
    Port: string;
    Sleep: unknown;
  }
  export interface RemoteOp {
    VMID: number;
    Command: string;
    Src: string;
  }
  export interface Command {
    Sub: string;
    VMID: number;
    Program: string;
    Args: string[];
    Src: string;
    Dst: string;
    Perms: string;
    Secrets: string[];
  }
  export interface Result {
    Output: string;
    Truncated: boolean;
    ExitCode: number;
  }
  export interface ExecInput {
    program: string;
    args: string[];
  }
  export interface ExecResult {
    exit_code: number;
    output: string;
    truncated: boolean;
  }
  /** POST /api/v1/hosts/{id}/containers/{vmid}/exec — Voert één toegestaan commando uit in LXC-container {vmid} van host {id}, alleen admin. Het requestveld voor {vmid} heet Vmid
(req.Vmid, een string). Stappen: (1) rt, err :=
needRuntime(ctx) (runtime.go); fout teruggeven. (2) vmid, err := ParseVMID(req.Vmid); fout teruggeven (ErrInvalidVMID, 400).
(3… */
  export function execCommand(a: { id: number; vmid: string; body: dbpct.ExecInput }): Promise<dbpct.ExecResult> {
    return request<dbpct.ExecResult>("POST", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/containers/${encodeURIComponent(String(a.vmid))}/exec`, {  }, a.body);
  }
}

export namespace dbsizing {
  export interface ListSupportedVersionsRequest {

  }
  export interface GetHostCapacityRequest {
    Host: number;
  }
  export interface ProposeSizingRequest {
    Body: dbsizing.ProposalInput;
  }
  export interface Runtime {
    Hosts: unknown;
    HostsRT: hosts.Runtime;
  }
  export interface NodeSpec {
    vcpu: number;
    memoryMb: number;
    diskGb: number;
  }
  export interface Policy {
    reserveMemoryMb: number;
    reserveCores: number;
    min: dbsizing.NodeSpec;
    max: dbsizing.NodeSpec;
  }
  export interface PolicyInput {
    reserveCores?: number | null;
    reserveMemoryGb?: number | null;
    minVcpu?: number | null;
    minMemoryGb?: number | null;
    minDiskGb?: number | null;
    maxVcpu?: number | null;
    maxMemoryGb?: number | null;
    maxDiskGb?: number | null;
  }
  export interface StorageFree {
    name: string;
    availGb: number;
  }
  export interface HostCapacity {
    cores: number;
    memFreeMb: number;
    storages: dbsizing.StorageFree[];
  }
  export interface NetworkInput {
    bridge: string;
    mode: string;
    ips: string[];
    gateway: string;
  }
  export interface ProposalInput {
    nodes: number;
    mode: string;
    resources?: dbsizing.NodeSpec | null;
    storage: string;
    network: dbsizing.NetworkInput;
    policy?: dbsizing.PolicyInput | null;
    host: number;
  }
  export interface Proposal {
    nodes: number;
    replicationFactor: number;
    mode: string;
    perNode: dbsizing.NodeSpec;
    storage: string;
    network: dbsizing.NetworkInput;
    warnings: string[];
    host: dbsizing.HostCapacity;
  }
  export interface SizingError {
    Base: unknown;
    Msg: string;
  }
  export interface CapacityError {
    Resource: string;
    Short: number;
    Unit: string;
    Need: number;
    Have: number;
    More: (dbsizing.CapacityError | null)[];
  }
  /** GET /api/v1/databases/sizing/versions — Geeft de versies van de ingebouwde YugabyteDB-catalogus: ybcatalog.Versions() (package fosyx-platform/features/ybcatalog), ongewijzigd, nieuwste eerst (de wizard kiest het eerste item als standaard). Gebruik NIET SupportedVersions(). Geen opslag, hostverbinding, sortering of filtering. */
  export function listSupportedVersions(a: Record<string, never> = {}): Promise<string[]> {
    return request<string[]>("GET", `/api/v1/databases/sizing/versions`, {  });
  }
  /** GET /api/v1/databases/sizing/host — Geeft de capaciteit van Core-host req.Host (0 = eerste host), of nil (200 met null) als er geen host is geregistreerd: geef LoadHostIfConfigured(ctx, req.Host) (host.go) ongewijzigd terug; fouten (ErrNotFound bij onbekende host, ErrHostUnavailable bij onbereikbaar) ook ongewijzigd. Geen ErrNotConfig… */
  export function getHostCapacity(a: { host?: number }): Promise<dbsizing.HostCapacity | null> {
    return request<dbsizing.HostCapacity | null>("GET", `/api/v1/databases/sizing/host`, { host: a.host });
  }
  /** POST /api/v1/databases/sizing/proposal — Geeft een dimensioneringsvoorstel zonder iets te installeren. Stappen, elke fout ongewijzigd teruggeven:
rf, err := ValidateNodes(Body.Nodes). pol, err := MergePolicy(Body.Policy). netw, err := ValidateNetwork(Body.Network, Body.Nodes).
host, err := LoadHost(ctx, Body.Host) (host.go). st, err := Cho… */
  export function proposeSizing(a: { body: dbsizing.ProposalInput }): Promise<dbsizing.Proposal> {
    return request<dbsizing.Proposal>("POST", `/api/v1/databases/sizing/proposal`, {  }, a.body);
  }
}

export namespace edition {
  export interface GetEditionRequest {

  }
  export interface ActivateEditionRequest {
    Body: edition.ActivateInput;
  }
  export interface InvalidKeyError {
    Reason: string;
  }
  export interface Manager {

  }
  export interface MemMembership {

  }
  export interface RedisMembership {

  }
  export interface ActivateInput {
    key: string;
  }
  export interface EditionView {
    edition: string;
    customer: string;
    max_nodes: number;
    cluster_mode: boolean;
    expires_at?: string | null;
  }
  export interface State {
    Payload?: license.Payload | null;
    ClusterMode: boolean;
  }
  export interface Runtime {
    Manager?: edition.Manager | null;
    Pub: unknown;
    TestMode: boolean;
  }
  /** GET /api/v1/edition — Haal currentRuntime() op. Geef ToEditionView(State{}) terug als de runtime of zijn Manager nil is.
Geef anders ToEditionView(rt.Manager.State()) terug. Zonder licentie is de JSON exact
{"edition":"CE","cluster_mode":false}. De actie geeft geen fout. */
  export function getEdition(a: Record<string, never> = {}): Promise<edition.EditionView> {
    return request<edition.EditionView>("GET", `/api/v1/edition`, {  });
  }
  /** POST /api/v1/edition/activate — Haal currentRuntime() op. Geef ErrNotConfigured terug als de runtime of zijn Manager nil is.
Trim req.Body.Key met strings.TrimSpace en roep licenseFromKey(rt, key, env) aan.
In testmodus geeft TEST-VALID-KEY een payload voor Acme met 3 nodes en expires_at gelijk aan
env.Now().AddDate(1, 0, 0). TEST… */
  export function activateEdition(a: { body: edition.ActivateInput }): Promise<edition.EditionView> {
    return request<edition.EditionView>("POST", `/api/v1/edition/activate`, {  }, a.body);
  }
}

export namespace events {
  export interface Event {
    specversion: string;
    id: string;
    source: string;
    type: string;
    subject: string;
    time: string;
    datacontenttype: string;
    data: unknown;
    tenantid: string;
  }
  export interface NewEventInput {
    Source: string;
    Type: string;
    Subject: string;
    DataContentType: string;
    Data: unknown;
    TenantID: string;
  }
  export interface Topic {
    Tenant: string;
    App: string;
    Entity: string;
    Action: string;
  }
}

export namespace gateway {
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface CreateAppRequest {
    Body: gateway.AppInput;
  }
  export interface ListAppsRequest {

  }
  export interface DeleteAppRequest {
    Name: string;
  }
  export interface App {
    name: string;
    upstream: string;
    version: string;
  }
  export interface AppInput {
    name: string;
    upstream: string;
    version: string;
  }
  export interface ConfigOptions {
    Issuer: string;
    ClientID: string;
    RateCount: number;
    RateWindow: number;
  }
  export interface UpstreamTarget {
    Scheme: string;
    Host: string;
    Port: number;
  }
  export interface YAMLLine {
    No: number;
    Indent: number;
    Text: string;
  }
  /** POST /api/v1/gateway/apps — Registreert een app bij de gateway, alleen admin (de middleware geeft anderen 403). Stappen: (1) fields =
ValidateAppInput(req.Body); bij fouten return App{}, FieldError{Fields: fields} (400, bv. "name: ..."). (2) app :=
NormalizeApp(req.Body). (3) err := UpdateApps(ctx, env.Deps.KV, func(apps []App… */
  export function createApp(a: { body: gateway.AppInput }): Promise<gateway.App> {
    return request<gateway.App>("POST", `/api/v1/gateway/apps`, {  }, a.body);
  }
  /** GET /api/v1/gateway/apps — Geeft alle geregistreerde apps gesorteerd op naam, alleen admin. apps, err := LoadApps(ctx, env.Deps.KV) (kv.go);
fout teruggeven; return apps (nooit nil: LoadApps geeft een lege, niet-nil slice). */
  export function listApps(a: Record<string, never> = {}): Promise<gateway.App[]> {
    return request<gateway.App[]>("GET", `/api/v1/gateway/apps`, {  });
  }
  /** DELETE /api/v1/gateway/apps/{name} — Verwijdert de app met die naam, alleen admin. Gebruik UpdateApps(ctx, env.Deps.KV, func(apps []App) ([]App, error) {
rest, found := RemoveApp(apps, req.Name); if !found { return nil, ErrNotFound }; return rest, nil }). Fout teruggeven. */
  export function deleteApp(a: { name: string }): Promise<void> {
    return request<void>("DELETE", `/api/v1/gateway/apps/${encodeURIComponent(String(a.name))}`, {  });
  }
}

export namespace gui {
  export interface SessionInfo {
    token: string;
    username: string;
    role: string;
  }
  export interface PageDef {
    Path: string;
    Title: string;
    AdminOnly: boolean;
  }
  export interface Decision {
    Status: number;
    Redirect: string;
  }
  export interface MenuItem {
    Label: string;
    Href: string;
    Icon: string;
    Active: boolean;
  }
  export interface ShellData {
    Title: string;
    Page: string;
    Username: string;
    Initial: string;
    Role: string;
    Menu: gui.MenuItem[];
    Message: unknown;
  }
}

export namespace hostperms {
  export type ConnLike = hosts.Conn;
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface FakePerms {
    Infos: hostperms.PermInfo[];
    Err: unknown;
    Calls: number;
  }
  export interface FakeSSH {
    Err: unknown;
    Targets: hostperms.SSHTarget[];
    Cmds: string[];
  }
  export interface GetPermissionsRequest {
    ID: number;
  }
  export interface FixPermissionsRequest {
    ID: number;
    Body: hostperms.FixInput;
  }
  export interface ProxmoxPerms {
    Client?: unknown | null;
    Insecure: boolean;
  }
  export interface Runtime {
    Hosts: unknown;
    HostsRT: hosts.Runtime;
    Perms: unknown;
    SSH: unknown;
    Resume: unknown;
    Audit: unknown;
    Log: unknown;
  }
  export interface SSHClient {

  }
  export interface FixInput {
    sleutel: string;
    wachtwoord: string;
  }
  export interface PrivStatus {
    recht: string;
    aanwezig: boolean;
  }
  export interface PermStatus {
    rol: string;
    rechten: hostperms.PrivStatus[];
    ontbrekend: string[];
    compleet: boolean;
  }
  export interface PermInfo {
    Role: string;
    RolePrivs: string[];
    Effective: string[];
  }
  export interface SSHTarget {
    Addr: string;
    User: string;
    Key: string;
    Password: string;
  }
  /** GET /api/v1/hosts/{id}/permissions — Geeft de rechtenstatus van het API-token van host {id}, alleen admin. Stappen: (1) rt, h, conn, info, err :=
loadAndInspect(ctx, req.ID) (inspect.go); fout teruggeven (ErrNotFound, ErrNoKey, ErrHostUnreachable, ErrCertInvalid). (2) return
BuildStatus(info), nil. Er wordt niets gewijzigd en niets gel… */
  export function getPermissions(a: { id: number }): Promise<hostperms.PermStatus> {
    return request<hostperms.PermStatus>("GET", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/permissions`, {  });
  }
  /** POST /api/v1/hosts/{id}/permissions/fix — Vult ontbrekende rechten van het token aan via SSH, alleen admin. Stappen: (1) fields := ValidateFixInput(req.Body); bij
fouten return PermStatus{}, FieldError{Fields: fields} (400) VÓÓR elke host-, Proxmox- of SSH-aanroep. (2) rt, h, conn, info,
err := loadAndInspect(ctx, req.ID) (inspect.go); fout… */
  export function fixPermissions(a: { id: number; body: hostperms.FixInput }): Promise<hostperms.PermStatus> {
    return request<hostperms.PermStatus>("POST", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/permissions/fix`, {  }, a.body);
  }
}

export namespace hosts {
  export interface Conn {
    Address: string;
    TokenID: string;
    TokenSecret: string;
    Node: string;
    SkipTLSVerify: boolean;
  }
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface DownloadCall {
    Storage: string;
    Template: string;
  }
  export interface FakeAdapter {
    Snap: hosts.Snapshot;
    Conts: hosts.Container[];
    CheckE: unknown;
    CapE: unknown;
    ContE: unknown;
    LastCon: hosts.Conn;
    Calls: number;
    Apps: hosts.Appliance[];
    TplStor: string[];
    TplPresent: Record<string, string[]>;
    UPID: string;
    AppsE: unknown;
    TplStorE: unknown;
    TplListE: unknown;
    DownE: unknown;
    Downloads: hosts.DownloadCall[];
  }
  export interface Host {
    id: number;
    naam: string;
    label: string;
    node: string;
    adres: string;
    token_id: string;
    token_secret_enc: string;
    status: string;
    snapshot: string;
    zelfondertekend: boolean;
    last_seen_at: string;
    created_at: string;
  }
  export interface CreateHostRequest {
    Body: hosts.HostInput;
  }
  export interface CheckHostConnectionRequest {
    Body: hosts.HostInput;
  }
  export interface ListHostsRequest {

  }
  export interface GetHostOverviewRequest {

  }
  export interface GetHostRequest {
    ID: number;
  }
  export interface GetHostHistoryRequest {
    ID: number;
  }
  export interface DeleteHostRequest {
    ID: number;
  }
  export interface ListContainersRequest {
    ID: number;
  }
  export interface ListTemplatesRequest {
    ID: number;
    Q: string;
  }
  export interface DownloadTemplateRequest {
    ID: number;
    Body: hosts.TemplateDownloadInput;
  }
  export interface ConnError {
    Kind: unknown;
    Text: string;
  }
  export interface InUseError {
    Apps: string[];
  }
  export interface ProxmoxAPI {
    Client?: unknown | null;
    Insecure?: unknown | null;
  }
  export interface Runtime {
    Adapter: unknown;
    Key: string;
    InUse: unknown;
  }
  export interface HostInput {
    naam: string;
    adres: string;
    token_id: string;
    token_secret: string;
    node: string;
    label: string;
    zelfondertekend_accepteren: boolean;
  }
  export interface Resource {
    totaal: number;
    gebruikt: number;
    vrij: number;
  }
  export interface Capaciteit {
    cpu: hosts.Resource;
    geheugen: hosts.Resource;
    schijf: hosts.Resource;
  }
  export interface HostView {
    id: number;
    naam: string;
    label: string;
    node: string;
    adres: string;
    token_id: string;
    status: string;
    laatst_gezien?: string | null;
    capaciteit: hosts.Capaciteit;
  }
  export interface HostOverview {
    hosts: hosts.HostView[];
    totalen: hosts.Capaciteit;
    online: number;
    offline: number;
  }
  export interface HostCheckResult {
    status: string;
    node: string;
    nodes: string[];
  }
  export interface HistoryPoint {
    tijd: number;
    cpu: number;
    geheugen: number;
    schijf: number;
  }
  export interface HostHistory {
    status: string;
    punten: hosts.HistoryPoint[];
  }
  export interface RRDPoint {
    time: number;
    cpu?: number | null;
    memused?: number | null;
    memtotal?: number | null;
    rootused?: number | null;
    roottotal?: number | null;
  }
  export interface CPUInfo {
    cores: number;
    usage_pct: number;
  }
  export interface MemInfo {
    used: number;
    total: number;
  }
  export interface StorageInfo {
    name: string;
    used: number;
    total: number;
  }
  export interface NetIface {
    name: string;
    status: string;
    rx_bytes: number;
    tx_bytes: number;
  }
  export interface Snapshot {
    cpu: hosts.CPUInfo;
    memory: hosts.MemInfo;
    storage: hosts.StorageInfo[];
    network: hosts.NetIface[];
  }
  export interface HostDetail extends hosts.HostView {
    cpu: hosts.CPUInfo;
    memory: hosts.MemInfo;
    storage: hosts.StorageInfo[];
    network: hosts.NetIface[];
  }
  export interface Container {
    id: number;
    name: string;
    status: string;
    cpu_pct: number;
    mem_used: number;
    mem_total: number;
    disk_used: number;
    disk_total: number;
  }
  export type FlexInt = number;
  export interface Appliance {
    template: string;
    package: string;
    os: string;
    type: string;
    version: string;
    section: string;
    description: string;
    size: hosts.FlexInt;
  }
  export interface StorageRow {
    storage: string;
    active: hosts.FlexInt;
    content: string;
  }
  export interface ContentRow {
    volid: string;
    content: string;
  }
  export interface TemplateInfo {
    naam: string;
    versie: string;
    omschrijving: string;
    grootte: number;
  }
  export interface TemplateDownloadInput {
    template: string;
    storage: string;
  }
  export interface TemplateDownloadResult {
    status: string;
    task_id: string;
    template: string;
    storage: string;
  }
  /** POST /api/v1/hosts — Registreert een Proxmox-host, alleen admin. Er mogen meerdere hosts naast elkaar bestaan. Stappen:
(1) rt, err := needRuntime(ctx); fout teruggeven. Is len(rt.Key) == 0: return HostView{}, ErrNoKey.
(2) existing, err := env.Store.ListHost(ctx, 1000, 0); fields := ValidateNewHost(req.Body, existing).… */
  export function createHost(a: { body: hosts.HostInput }): Promise<hosts.HostView> {
    return request<hosts.HostView>("POST", `/api/v1/hosts`, {  }, a.body);
  }
  /** POST /api/v1/hosts/check — Test de verbinding zonder iets op te slaan (knop 'Verbinding testen'), alleen admin. Stappen: (1) rt, err := needRuntime(ctx).
(2) fields := ValidateHostInput(req.Body); is de naam leeg, delete(fields, "naam") — check eist geen naam (het
formulier kent die pas na de node). Een te lange naam blijft e… */
  export function checkHostConnection(a: { body: hosts.HostInput }): Promise<hosts.HostCheckResult> {
    return request<hosts.HostCheckResult>("POST", `/api/v1/hosts/check`, {  }, a.body);
  }
  /** GET /api/v1/hosts — Geeft alle geregistreerde hosts (op ID, maximaal 100), alleen admin. hs, err := env.Store.ListHost(ctx, 100, 0); fout
teruggeven. Zet elke Host om met ToHostViewFull (inclusief label, node en capaciteit uit de laatst bekende gegevens); het
resultaat is nooit nil. Geen verbinding met Proxmox. */
  export function listHosts(a: Record<string, never> = {}): Promise<hosts.HostView[]> {
    return request<hosts.HostView[]>("GET", `/api/v1/hosts`, {  });
  }
  /** GET /api/v1/hosts/overview — Overzicht van alle hosts met live status, alleen admin. Stappen: (1) rt, err := needRuntime(ctx); hs, err :=
env.Store.ListHost(ctx, 100, 0). (2) Ververs elke host: per host in een eigen goroutine (sync.WaitGroup, resultaat op
eigen index): conn, err := connFor(rt, h); bij fout van connFor geldt de … */
  export function getHostOverview(a: Record<string, never> = {}): Promise<hosts.HostOverview> {
    return request<hosts.HostOverview>("GET", `/api/v1/hosts/overview`, {  });
  }
  /** GET /api/v1/hosts/{id} — Geeft status en capaciteit van host {id}, alleen admin. Stappen: (1) h, err := env.Store.GetHost(ctx, req.ID); fout
teruggeven (ErrNotFound). (2) rt, err := needRuntime(ctx); conn, err := connFor(rt, h) (runtime.go, ontsleutelt het token en
zet conn.Node = h.Node; fout teruggeven). (3) cctx met cont… */
  export function getHost(a: { id: number }): Promise<hosts.HostDetail> {
    return request<hosts.HostDetail>("GET", `/api/v1/hosts/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** GET /api/v1/hosts/{id}/history — Verloop van het laatste uur (CPU, geheugen en schijf in procenten, per minuut) van host {id}, alleen admin. Stappen:
(1) h, err := env.Store.GetHost (ErrNotFound); rt, err := needRuntime(ctx); conn, err := connFor(rt, h).
(2) ha, ok := rt.Adapter.(HistoryAdapter); !ok => return HostHistory{Status: h… */
  export function getHostHistory(a: { id: number }): Promise<hosts.HostHistory> {
    return request<hosts.HostHistory>("GET", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/history`, {  });
  }
  /** DELETE /api/v1/hosts/{id} — Verwijdert host {id} met het opgeslagen (versleutelde) token, alleen admin. Stappen: (1) _, err := env.Store.GetHost(ctx,
req.ID); fout teruggeven (ErrNotFound). (2) rt, err := needRuntime(ctx); is rt.InUse != nil: apps, err := rt.InUse(ctx,
req.ID); fout teruggeven; len(apps) > 0 => return InUseErr… */
  export function deleteHost(a: { id: number }): Promise<void> {
    return request<void>("DELETE", `/api/v1/hosts/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** GET /api/v1/hosts/{id}/containers — Geeft de containers van host {id}, alleen admin. h, err := env.Store.GetHost; rt, err := needRuntime(ctx);
conn, err := connFor(rt, h) (conn.Node = h.Node). cctx met CheckTimeout; cs, err := rt.Adapter.Containers(cctx, conn). Bij een fout:
h = MarkOffline(h); env.Store.UpdateHost(ctx, &h) en return … */
  export function listContainers(a: { id: number }): Promise<hosts.Container[]> {
    return request<hosts.Container[]>("GET", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/containers`, {  });
  }
  /** GET /api/v1/hosts/{id}/templates — Zoekt de beschikbare LXC-templates (Proxmox-catalogus aplinfo) van host {id}, alleen admin. Stappen: (1) h, err :=
env.Store.GetHost(ctx, req.ID); fout teruggeven (ErrNotFound). (2) rt, err := needRuntime(ctx); conn, err := connFor(rt, h)
(ErrNoKey); fouten teruggeven. (3) cctx, cancel := context.Wi… */
  export function listTemplates(a: { id: number; q?: string }): Promise<hosts.TemplateInfo[]> {
    return request<hosts.TemplateInfo[]>("GET", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/templates`, { q: a.q });
  }
  /** POST /api/v1/hosts/{id}/templates/download — Downloadt een LXC-template naar een datastore van host {id}, alleen admin. De download start alleen; er wordt NIET op de
Proxmox-taak gewacht. Stappen: (1) fields := ValidateDownloadInput(req.Body); bij fouten return
TemplateDownloadResult{}, FieldError{Fields: fields} (400, vóór elke opslag- of Pro… */
  export function downloadTemplate(a: { id: number; body: hosts.TemplateDownloadInput }): Promise<hosts.TemplateDownloadResult> {
    return request<hosts.TemplateDownloadResult>("POST", `/api/v1/hosts/${encodeURIComponent(String(a.id))}/templates/download`, {  }, a.body);
  }
}

export namespace hosttoken {
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface CertError {
    Fingerprint: string;
  }
  export interface SetupTokenRequest {
    Body: hosttoken.TokenSetupInput;
  }
  export interface ProxmoxClient {

  }
  export interface Runtime {
    NewClient: unknown;
    Log: unknown;
  }
  export interface UnexpectedStatusError {
    Status: number;
  }
  export interface TokenSetupInput {
    host_url: string;
    admin_user: string;
    admin_password: string;
    admin_token: string;
    user: string;
    role: string;
    token_name: string;
    trust_fingerprint: string;
    replace: boolean;
  }
  export interface TokenSetupResult {
    token_id: string;
    token_secret: string;
    connection_ok: boolean;
  }
  export interface ClientSpec {
    BaseURL: string;
    AdminUser: string;
    AdminPassword: string;
    AdminToken: string;
    TrustFingerprint: string;
  }
  /** POST /api/v1/hosts/token-setup — Maakt op een Proxmox-host het API-token voor Core aan, alleen admin, zonder SSH. Stappen:
(1) in, fields := ValidateSetupInput(req.Body); bij fouten return TokenSetupResult{}, FieldError{Fields: fields}
(vóór elke netwerkaanroep). (2) rt, err := needRuntime(ctx) (runtime.go); fout teruggeven.
(3) c … */
  export function setupToken(a: { body: hosttoken.TokenSetupInput }): Promise<hosttoken.TokenSetupResult> {
    return request<hosttoken.TokenSetupResult>("POST", `/api/v1/hosts/token-setup`, {  }, a.body);
  }
}

export namespace huisstijl {
  export interface FontFace {
    Family: string;
    File: string;
    Weight: number;
    Style: string;
    Source: string;
    License: string;
  }
  export interface TokenRow {
    Name: string;
    Group: string;
    Light: string;
    Dark: string;
    LightMissing: boolean;
    DarkMissing: boolean;
  }
  export interface ColorPair {
    Fg: string;
    Bg: string;
  }
  export interface Section {
    ID: string;
    Title: string;
  }
  export interface TextStyle {
    Label: string;
    Class: string;
    Tag: string;
    Sample: string;
  }
  export interface LogoView {
    Title: string;
    URL: string;
    Plate: string;
  }
  export interface AppIconView {
    Name: string;
    URL: string;
  }
  export interface ButtonDemo {
    Label: string;
    Variant: string;
    State: string;
    Class: string;
    Disabled: boolean;
  }
  export interface PageData {
    Sections: huisstijl.Section[];
    Colors: huisstijl.TokenRow[];
    Typography: huisstijl.TokenRow[];
    Spacing: huisstijl.TokenRow[];
    Shapes: huisstijl.TokenRow[];
    Fonts: huisstijl.FontFace[];
    TextStyles: huisstijl.TextStyle[];
    Logos: huisstijl.LogoView[];
    AppIcons: huisstijl.AppIconView[];
    MenuIcons: string[];
    UserMenu: string[];
    Buttons: huisstijl.ButtonDemo[];
  }
  export interface Tokens {
    shared: Record<string, string>;
    light: Record<string, string>;
    dark: Record<string, string>;
  }
}

export namespace installs {
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface StepError {
    Step: string;
    Err: unknown;
  }
  export interface Installation {
    id: number;
    module: string;
    version: string;
    host_id: number;
    status: string;
    step: string;
    progress: number;
    vmid: number;
    row_created: boolean;
    log_json: string;
    created_at: string;
    updated_at: string;
  }
  export interface StartInstallRequest {
    Naam: string;
    Body: installs.InstallInput;
  }
  export interface GetInstallRequest {
    Naam: string;
    ID: number;
  }
  export interface FakeProvisioner {
    VMID: number;
    Addr: string;
    CreateE: unknown;
    InstallE: unknown;
    StartE: unknown;
    AddressE: unknown;
    DeleteE: unknown;
    ErrAfterID: boolean;
    OnCall: unknown;
    Spec: installs.ProvisionSpec;
  }
  export interface ProxmoxProvisioner {
    Client?: unknown | null;
    Sleep: unknown;
    PollEvery: number;
    TaskTimeout: number;
  }
  export interface Runtime {
    Hosts: unknown;
    HostsRT: hosts.Runtime;
    Modules: unknown;
    Prov: unknown;
    Queue: unknown;
    Probe: unknown;
    Sleep: unknown;
    Spec: installs.SpecDefaults;
    ModDB: unknown;
    PushEnv: unknown;
  }
  export interface KVQueue {
    KV: unknown;
  }
  export type HostRef = string;
  export interface InstallInput {
    host: installs.HostRef;
    versie: string;
  }
  export interface InstallStarted {
    id: number;
    status: string;
    bestaand: boolean;
  }
  export interface LogLine {
    tijd: string;
    stap: string;
    niveau: string;
    tekst: string;
  }
  export interface InstallView {
    id: number;
    module: string;
    versie: string;
    host: number;
    status: string;
    stap: string;
    voortgang: number;
    log: installs.LogLine[];
    aangemaakt: string;
    bijgewerkt: string;
  }
  export interface ProvisionSpec {
    Hostname: string;
    Template: string;
    Storage: string;
    Bridge: string;
    Cores: number;
    MemoryMB: number;
    DiskGB: number;
    Description: string;
  }
  export interface SpecDefaults {
    TemplateStorage: string;
    RootfsStorage: string;
    Bridge: string;
  }
  /** POST /api/v1/modules/{naam}/install — Start een installatie van module {naam} als achtergrondtaak, alleen admin. Stappen: (1) rt, err := needRuntime(ctx)
(runtime.go); fout teruggeven. (2) fields := ValidateInstallInput(req.Body); len(fields) > 0: return InstallStarted{},
FieldError{Fields: fields}. (3) entry, ok := modules.FindModule(m… */
  export function startInstall(a: { naam: string; body: installs.InstallInput }): Promise<installs.InstallStarted> {
    return request<installs.InstallStarted>("POST", `/api/v1/modules/${encodeURIComponent(String(a.naam))}/install`, {  }, a.body);
  }
  /** GET /api/v1/modules/{naam}/install — Geeft status, voortgang, huidige stap en log van een installatie van module {naam}, alleen admin. Zonder query id de
nieuwste, met id die ene. Stappen: (1) entry, ok := modules.FindModule(modules.CurrentCatalog(), req.Naam); !ok: return
nil, ErrModuleUnknown. (2) list, err := env.Store.ListInstallat… */
  export function getInstall(a: { naam: string; id?: number }): Promise<installs.InstallView | null> {
    return request<installs.InstallView | null>("GET", `/api/v1/modules/${encodeURIComponent(String(a.naam))}/install`, { id: a.id });
  }
}

export namespace license {
  export interface CLIEnv {
    Stdout: unknown;
    Stderr: unknown;
    Now: unknown;
    Rand: unknown;
    Getenv: unknown;
    ReadFile: unknown;
    WriteFile: unknown;
  }
  export interface IssueLicenseRequest {
    Body: license.CreateLicenseInput;
  }
  export interface ListLicensesRequest {
    Limit: number;
    Offset: number;
  }
  export interface GetLicenseRequest {
    ID: number;
  }
  export interface RevokeLicenseRequest {
    ID: number;
  }
  export interface IssueInput {
    Customer: string;
    Expires: string;
    MaxNodes: number;
  }
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface StubStore {

  }
  export type Status = string;
  export interface Payload {
    customer: string;
    issued_at: string;
    expires_at: string;
    max_nodes: number;
    key_id: string;
  }
  export interface Result {
    Status: license.Status;
    Payload: license.Payload;
  }
  export type PublicKey = unknown;
  export interface CreateLicenseInput {
    customer: string;
    expires_at: string;
    max_nodes: number;
  }
  export interface LicenseRecord {
    id: number;
    customer: string;
    max_nodes: number;
    key_id: string;
    issued_at: string;
    expires_at: string;
    key: string;
    revoked_at?: string | null;
  }
  export interface LicenseView {
    id: number;
    customer: string;
    max_nodes: number;
    key_id: string;
    issued_at: string;
    expires_at: string;
    status: string;
    revoked_at?: string | null;
    key: string;
  }
  export interface LicensePage {
    items: license.LicenseView[];
    total: number;
    limit: number;
    offset: number;
  }
  /** POST /api/v1/licenses — Geeft een getekende licentiesleutel uit. Stappen: (1) fields = ValidateCreateLicense(req.Body, env.Now()) (logic_issue.go);
bij fouten return FieldError{Fields: fields} (400 met uitleg per veld). (2) value = LookupEnv("LICENSE_PRIVATE_KEY")
(types.go); priv, err = LoadPrivateKey(value, ReadFile); bi… */
  export function issueLicense(a: { body: license.CreateLicenseInput }): Promise<license.LicenseView> {
    return request<license.LicenseView>("POST", `/api/v1/licenses`, {  }, a.body);
  }
  /** GET /api/v1/licenses — Pagina met uitgegeven licenties, nieuwste eerst, zonder privésleutel. Stappen: (1) limit, offset, fields =
ValidatePaging(req.Limit, req.Offset); bij fouten return FieldError{Fields: fields}. (2) recs, total, err =
listLicenses(ctx, env.Deps.KV, limit, offset) (kvstore.go). (3) zet elke rec om met T… */
  export function listLicenses(a: { limit?: number; offset?: number }): Promise<license.LicensePage> {
    return request<license.LicensePage>("GET", `/api/v1/licenses`, { limit: a.limit, offset: a.offset });
  }
  /** GET /api/v1/licenses/{id} — (1) rec, err = loadLicense(ctx, env.Deps.KV, req.ID) (kvstore.go; onbekend geeft ErrNotFound; fout teruggeven).
(2) return ToLicenseView(rec, env.Now()). */
  export function getLicense(a: { id: number }): Promise<license.LicenseView> {
    return request<license.LicenseView>("GET", `/api/v1/licenses/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** POST /api/v1/licenses/{id}/revoke — Registreert dat een licentie is ingetrokken (alleen een registratie; offline verificatie kent geen intrekking).
(1) rec, err = loadLicense(ctx, env.Deps.KV, req.ID); fout teruggeven (ErrNotFound blijft). (2) rec = RevokeRecord(rec, env.Now())
(houdt een eerdere RevokedAt vast, dus twee keer intrekke… */
  export function revokeLicense(a: { id: number }): Promise<license.LicenseView> {
    return request<license.LicenseView>("POST", `/api/v1/licenses/${encodeURIComponent(String(a.id))}/revoke`, {  });
  }
}

export namespace licensecheck {
  export type Class = string;
  export interface Dependency {
    Module: string;
    Version: string;
    License: string;
    Source: string;
  }
  export interface Exception {
    module: string;
    reason: string;
    date: string;
  }
  export interface Config {
    exceptions: licensecheck.Exception[];
  }
  export interface Result {
    Dep: licensecheck.Dependency;
    Class: licensecheck.Class;
    Verdict: string;
    Note: string;
  }
}

export namespace logs {
  export interface DiskLog {

  }
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface CreateLogRequest {
    Body: logs.LogInput;
  }
  export interface SearchLogsRequest {
    TenantID: string;
    From: string;
    Until: string;
    Source: string;
    Text: string;
  }
  export interface LogEntry {
    time: string;
    source: string;
    text: string;
  }
  export interface LogInput {
    tenant_id: string;
    time: string;
    source: string;
    text: string;
  }
  export interface LogQuery {
    From: string;
    Until: string;
    Source: string;
    Text: string;
  }
  export interface LogList {
    items: logs.LogEntry[];
  }
  export interface DiskConfig {
    Dir: string;
    DefaultDays: number;
    MaxBytes: number;
  }
  /** POST /api/v1/logs — Slaat één logregel op voor de tenant van het request. Stappen: (1) tenant, err = TenantKey(ctx, who) (scope.go);
fout teruggeven. (2) CheckTenant(req.Body.TenantID, tenant) (scope.go): fout teruggeven (ErrForbidden); dit gebeurt
vóór elke andere actie, dus er wordt dan niets gelezen of geschreven. (… */
  export function createLog(a: { body: logs.LogInput }): Promise<logs.LogEntry> {
    return request<logs.LogEntry>("POST", `/api/v1/logs`, {  }, a.body);
  }
  /** GET /api/v1/logs — Zoekt logregels van de tenant van het request. Stappen: (1) tenant, err = TenantKey(ctx, who); fout teruggeven.
(2) CheckTenant(req.TenantID, tenant): fout teruggeven (ErrForbidden), vóór elke leesactie. (3) q, fields =
ValidateSearch(req.From, req.Until, req.Source, req.Text); bij fouten return Fie… */
  export function searchLogs(a: { tenant_id?: string; from?: string; until?: string; source?: string; text?: string }): Promise<logs.LogList> {
    return request<logs.LogList>("GET", `/api/v1/logs`, { tenant_id: a.tenant_id, from: a.from, until: a.until, source: a.source, text: a.text });
  }
}

export namespace moddb {
  export interface PGAdmin {
    DB?: unknown | null;
  }
  export interface FakeAdmin {
    FailContains: string;
    FailWith: unknown;
  }
  export interface ModuleDatabase {
    id: number;
    module: string;
    db_name: string;
    role_name: string;
    status: string;
    fresh: boolean;
    created_at: string;
    updated_at: string;
  }
  export interface ReserveDatabaseRequest {
    Naam: string;
  }
  export interface RemoveModuleDatabaseRequest {
    Naam: string;
    Actie: string;
    Bevestig: boolean;
  }
  export interface Runtime {
    Admin: unknown;
    Addr: string;
    Rand: unknown;
  }
  export interface Service {
    Store: unknown;
    Admin: unknown;
    Addr: string;
    Rand: unknown;
    Now: unknown;
  }
  export interface DatabaseView {
    module: string;
    database: string;
    role: string;
    status: string;
  }
  export interface PlanStep {
    SQL: string;
    Undo: string;
  }
  /** POST /api/v1/modules/{naam}/database — Reserveert de database-administratie voor module {naam}; er wordt hier GEEN SQL uitgevoerd en er komt GEEN
wachtwoord in het antwoord. Stappen: (1) key := moduleKey(req.Naam); db, err := ModuleDBName(req.Naam); fout
teruggeven (ErrInvalidModule). (2) rec, err := env.Store.GetModuleDatabaseByModule(c… */
  export function reserveDatabase(a: { naam: string }): Promise<moddb.DatabaseView> {
    return request<moddb.DatabaseView>("POST", `/api/v1/modules/${encodeURIComponent(String(a.naam))}/database`, {  });
  }
  /** DELETE /api/v1/modules/{naam}/database — Bewaart of verwijdert de database van module {naam}, alleen met bevestig=true. Stappen: (1) action, err :=
ParseAction(req.Actie); fout teruggeven (ErrInvalidAction). (2) !req.Bevestig: return ErrNotConfirmed (er
gebeurt niets). (3) _, err = ModuleDBName(req.Naam); fout teruggeven. (4) _, err =
env.… */
  export function removeModuleDatabase(a: { naam: string; actie?: string; bevestig?: boolean }): Promise<void> {
    return request<void>("DELETE", `/api/v1/modules/${encodeURIComponent(String(a.naam))}/database`, { actie: a.actie, bevestig: a.bevestig });
  }
}

export namespace modules {
  export interface InstalledModule {
    id: number;
    name: string;
    version: string;
    installed_at: string;
  }
  export interface ListModulesRequest {

  }
  export interface GetModuleRequest {
    Naam: string;
  }
  export interface CatalogEntry {
    naam: string;
    versie: string;
    beschrijving: string;
    edities: string[];
    afhankelijkheden: string[];
    mvp_klaar: boolean;
  }
  export interface ModuleView {
    naam: string;
    versie: string;
    beschrijving: string;
    edities: string[];
    afhankelijkheden: string[];
    mvp_klaar: boolean;
    geinstalleerd: boolean;
    installeerbaar: boolean;
    reden: string;
    ontbrekend: string[];
    installatievolgorde: string[];
  }
  export interface ModulePage {
    items: modules.ModuleView[];
    total: number;
  }
  /** GET /api/v1/modules — Geeft de hele catalogus met de installatiestatus. Stappen: (1) rows, err = env.Store.ListInstalledModule(ctx, 1000, 0);
fout teruggeven. (2) installed = InstalledSet(rows) (logic.go). (3) return BuildModulePage(CurrentCatalog(), installed)
(catalog.go). Items is nooit nil; Total = aantal modules in … */
  export function listModules(a: Record<string, never> = {}): Promise<modules.ModulePage> {
    return request<modules.ModulePage>("GET", `/api/v1/modules`, {  });
  }
  /** GET /api/v1/modules/{naam} — Geeft één module (zelfde velden als in de lijst). Stappen: (1) cat = CurrentCatalog(); entry, ok = FindModule(cat,
req.Naam) (hoofdletterongevoelig); !ok -> return ModuleView{}, ErrNotFound. (2) rows, err =
env.Store.ListInstalledModule(ctx, 1000, 0); fout teruggeven. (3) return BuildModuleView(cat,… */
  export function getModule(a: { naam: string }): Promise<modules.ModuleView> {
    return request<modules.ModuleView>("GET", `/api/v1/modules/${encodeURIComponent(String(a.naam))}`, {  });
  }
}

export namespace monitoring {
  export interface AppState {
    id: number;
    host_id: number;
    app: string;
    healthy: boolean;
    updated_at: string;
  }
  export interface GetMonitoringRequest {

  }
  export interface LiveSource {
    Env: unknown;
    RT: hosts.Runtime;
    KV: unknown;
  }
  export interface HTTPProber {
    Client?: unknown | null;
  }
  export interface OutboxEmitter {
    Now: unknown;
  }
  export interface Runtime {
    Source: unknown;
    Prober: unknown;
    Emit: unknown;
    DB: unknown;
  }
  export interface HostRef {
    id: number;
    naam: string;
  }
  export interface ModuleRef {
    Name: string;
    Upstream: string;
    Version: string;
  }
  export interface AppStatus {
    naam: string;
    containerstatus: string;
    gezondheid: string;
    cpu_procent: number;
    geheugen_gebruikt: number;
    geheugen_totaal: number;
    schijf_gebruikt: number;
    schijf_totaal: number;
    versie: string;
    niet_gezond: boolean;
  }
  export interface HostMonitor {
    id: number;
    naam: string;
    status: string;
    applicaties: monitoring.AppStatus[];
    databases: dbhealth.ClusterStatus[];
  }
  export interface StatusChange {
    Tenant: string;
    Host: monitoring.HostRef;
    App: string;
    Versie: string;
    Old: string;
    New: string;
    At: string;
  }
  export interface ChangeData {
    host: monitoring.HostRef;
    applicatie: string;
    tenant: string;
    versie: string;
    oude_status: string;
    nieuwe_status: string;
    tijdstip: string;
  }
  /** GET /api/v1/monitoring — Meet alle hosts en geeft per host de applicaties en de databaseclusters, alleen admin. Stappen: (1) rt, err := needRuntime(ctx); fout
teruggeven. (2) refs, err := rt.Source.Hosts(ctx); fout teruggeven. (3) mods, err := rt.Source.Modules(ctx); bij een fout
log.Printf (zonder gegevens) en mods = nil: … */
  export function getMonitoring(a: Record<string, never> = {}): Promise<monitoring.HostMonitor[]> {
    return request<monitoring.HostMonitor[]>("GET", `/api/v1/monitoring`, {  });
  }
}

export namespace operations {
  export interface Operation {
    id: string;
    tenant_id: number;
    cluster_id: number;
    op_type: string;
    status: string;
    reason: string;
    progress: number;
    created_at: string;
    updated_at: string;
  }
  export interface OpStep {
    id: string;
    operation_id: string;
    seq: number;
    name: string;
    status: string;
    resumable: boolean;
    updated_at: string;
  }
  export interface OpLog {
    id: string;
    operation_id: string;
    step_seq: number;
    level: string;
    message: string;
    created_at: string;
  }
  export interface GetOperationRequest {
    ID: string;
  }
  export interface ListOperationLogsRequest {
    ID: string;
    Step: string;
    After: string;
    Limit: string;
  }
  export interface RetryOperationRequest {
    ID: string;
  }
  export interface Runtime {
    Catalog: unknown;
    Go: unknown;
  }
  export interface StepDef {
    Name: string;
    Resumable: boolean;
    Run: unknown;
  }
  export interface Recovery {
    Action: string;
    StepSeq: number;
    Reason: string;
  }
  export interface RecoverResult {
    Resumed: number;
    Failed: number;
    ResumeIDs: string[];
  }
  export interface OperationView {
    id: string;
    clusterId: number;
    type: string;
    status: string;
    reason: string;
    progress: number;
    createdAt: string;
    updatedAt: string;
  }
  export interface StepView {
    seq: number;
    name: string;
    status: string;
    resumable: boolean;
    lastLog: string;
  }
  export interface LogView {
    id: string;
    stepSeq: number;
    level: string;
    message: string;
    createdAt: string;
  }
  export interface OperationDetail extends operations.OperationView {
    steps: operations.StepView[];
  }
  export interface LogPage {
    items: operations.LogView[];
    next: string;
  }
  /** GET /api/v1/operations/{id} — Leest een operatie van de eigen tenant met al zijn stappen. Stappen: (1) op, err := loadOwned(ctx, env, who, req.ID)
(service.go; geeft ErrNotFound bij een onbekend id of een operatie van een andere tenant); fout ongewijzigd teruggeven.
(2) return loadDetail(ctx, env, op) (service.go; Steps is nooit… */
  export function getOperation(a: { id: string }): Promise<operations.OperationDetail> {
    return request<operations.OperationDetail>("GET", `/api/v1/operations/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** GET /api/v1/operations/{id}/logs — Logregels van een operatie met keyset-cursor op ID, zonder totaal. Stappen: (1) op, err := loadOwned(ctx, env, who,
req.ID); fout teruggeven (ErrNotFound). (2) logs, err := env.Store.ListLogsByOperation(ctx, op.ID) (staat op ID
oplopend). (3) return PageLogs(logs, ParseStep(req.Step), req.After, Par… */
  export function listOperationLogs(a: { id: string; step?: string; after?: string; limit?: string }): Promise<operations.LogPage> {
    return request<operations.LogPage>("GET", `/api/v1/operations/${encodeURIComponent(String(a.id))}/logs`, { step: a.step, after: a.after, limit: a.limit });
  }
  /** POST /api/v1/operations/{id}/retry — Opnieuw proberen vanaf de mislukte stap, alleen admin. Stappen: (1) op, err := loadOwned(ctx, env, who, req.ID);
fout teruggeven. (2) steps, err := env.Store.ListStepsByOperation(ctx, op.ID). (3) newOp, newStep, err :=
PlanRetry(op, steps, env.Now()); ErrInvalidTransition (operatie niet FAILED) onge… */
  export function retryOperation(a: { id: string }): Promise<operations.OperationDetail> {
    return request<operations.OperationDetail>("POST", `/api/v1/operations/${encodeURIComponent(String(a.id))}/retry`, {  });
  }
}

export namespace outbox {
  export interface Dispatcher {
    Queue: unknown;
    Bus: unknown;
    Cfg: outbox.Config;
    Now: unknown;
  }
  export interface GetStatsRequest {

  }
  export interface MemQueue {

  }
  export type Status = string;
  export interface Item {
    id: string;
    tenant_id: string;
    topic: string;
    payload: string;
    status: outbox.Status;
    attempts: number;
    next_at: string;
    created_at: string;
  }
  export interface Counts {
    pending: number;
    sent: number;
    dead: number;
  }
  export interface StatsView {
    tenant_id: string;
    pending: number;
    sent: number;
    dead: number;
  }
  export interface Config {
    MaxAttempts: number;
    BaseDelay: number;
    MaxDelay: number;
    BatchSize: number;
  }
  export interface Writer {
    Queue: unknown;
    Now: unknown;
    Rand: unknown;
  }
  /** GET /api/v1/outbox/stats — Geeft de tellers van de outbox van de EIGEN tenant, alleen voor admin (de middleware geeft anderen 403).
Stappen: (1) tenant = TenantKey(ctx, who) (access.go). (2) c, err = CurrentQueue().Counts(ctx, tenant); fout
teruggeven. (3) return StatsView{TenantID: tenant, Pending: c.Pending, Sent: c.Sent, D… */
  export function getStats(a: Record<string, never> = {}): Promise<outbox.StatsView> {
    return request<outbox.StatsView>("GET", `/api/v1/outbox/stats`, {  });
  }
}

export namespace platform {
  export interface Principal {
    id: number;
    username: string;
    role: string;
    tenant_id: number;
  }
  export interface Config {
    Port: string;
    DBDSN: string;
    JWTSecret: string;
    DataDir: string;
    RedisURL: string;
  }
  export interface Identity {
    id: string;
    username: string;
    role: string;
    tenant_id: string;
  }
  export interface FosyxIDConfig {
    Issuer: string;
    Audience: string;
    Client?: unknown | null;
    Now: unknown;
  }
  export interface FosyxIDVerifier {

  }
  export interface ErrorBody {
    error: string;
    code: string;
    fields: Record<string, string>;
  }
  export interface MemoryKV {

  }
  export interface RedisKV {

  }
  export type Labels = Record<string, string>;
  export interface Registry {

  }
  export type ReadyBody = Record<string, string>;
  export interface StatusView {
    status: string;
    version: string;
    components: Record<string, string>;
  }
  export interface Monitor {
    Reg?: platform.Registry | null;
    Redis: unknown;
    BusUp: unknown;
    Now: unknown;
    Version: string;
    Timeout: number;
    Collectors: unknown[];
  }
  export interface OpenAPIRoute {
    Method: string;
    Path: string;
    Roles: string[];
  }
  export interface RateLimitConfig {
    Limit: number;
    LoginLimit: number;
    Window: number;
  }
  export interface RateStatus {
    Allowed: boolean;
    Remaining: number;
    RetryAfter: number;
  }
  export interface TenantContext {
    ID: number;
    Slug: string;
    Source: string;
  }
}

export namespace registration {
  export interface GatewayKV {
    KV: unknown;
  }
  export interface MemIdentity {
    Clients: Record<string, registration.ClientSpec>;
    FailEnsure: unknown;
    FailRemove: unknown;
  }
  export interface MemBus {
    Topics: Record<string, boolean>;
    FailEnsure: unknown;
    FailRemove: unknown;
  }
  export interface MemMonitor {
    Targets: Record<string, registration.MonitorTarget>;
    FailEnsure: unknown;
    FailRemove: unknown;
  }
  export interface Module {
    Name: string;
    Upstream: string;
    Version: string;
  }
  export interface ClientSpec {
    ClientID: string;
    Roles: string[];
  }
  export interface MonitorTarget {
    Name: string;
    URL: string;
  }
  export interface Step {
    Name: string;
    Do: unknown;
  }
  export interface CleanupStep {
    Name: string;
    Do: unknown;
  }
  export interface StepFailure {
    Step: string;
    Err: unknown;
  }
  export interface Registrar {
    Gateway: unknown;
    Identity: unknown;
    Bus: unknown;
    Monitor: unknown;
    Audit: unknown;
    Tenants: unknown;
  }
}

export namespace settings {
  export interface SQLRepo {

  }
  export interface MemRepo {

  }
  export interface Settings {
    local_storage: boolean;
    local_logging: boolean;
    edition: string;
  }
  export interface Input {
    local_storage?: boolean | null;
    local_logging?: boolean | null;
    edition?: string | null;
  }
  export interface Decision {
    Next: settings.Settings;
    NeedMove: boolean;
  }
  export interface PlanError {
    Status: number;
    Msg: string;
  }
}

export namespace sqlconsole {
  export interface ConsoleHistory {
    id: number;
    tenant_id: number;
    user_id: number;
    cluster_id: number;
    database_name: string;
    db_user: string;
    sql_text: string;
    status: string;
    row_count: number;
    duration_ms: number;
    created_at: string;
  }
  export interface OpenSessionRequest {
    Body: sqlconsole.OpenInput;
  }
  export interface RunQueryRequest {
    ID: string;
    Body: sqlconsole.QueryInput;
  }
  export interface CloseSessionRequest {
    ID: string;
  }
  export interface ListHistoryRequest {
    Cluster: number;
    After: number;
    Limit: number;
  }
  export interface PGXOpener {

  }
  export interface Registry {

  }
  export interface Runtime {
    Clusters: unknown;
    OpenSecret: unknown;
    Connector: unknown;
    Sessions?: sqlconsole.Registry | null;
    Audit: unknown;
    NewID: unknown;
    Idle: number;
  }
  export interface OpenInput {
    cluster_id: number;
    database: string;
    user: string;
  }
  export interface SessionView {
    id: string;
    cluster_id: number;
    database: string;
    user: string;
    expires_at: string;
  }
  export interface QueryInput {
    sql: string;
    limit: number;
    timeout_seconds: number;
  }
  export interface QueryResult {
    status: string;
    columns: string[];
    rows: unknown[][];
    row_count: number;
    truncated: boolean;
    message: string;
    error: string;
    duration_ms: number;
  }
  export interface HistoryItem {
    id: number;
    database: string;
    user: string;
    sql: string;
    status: string;
    rows: number;
    duration_ms: number;
    created_at: string;
  }
  export interface HistoryPage {
    items: sqlconsole.HistoryItem[];
    next: string;
  }
  export interface RawResult {
    Columns: string[];
    Rows: unknown[][];
    Affected: number;
  }
  export interface SessionInfo {
    ID: string;
    UserID: number;
    Username: string;
    TenantID: number;
    ClusterID: number;
    Database: string;
    DBUser: string;
    Secret: string;
    CreatedAt: string;
  }
  /** POST /api/v1/databases/sqlconsole/sessions — Opent een console-sessie met eigen verbindingspool, alleen admin. in := req.Body. Stappen: (1) rt, err := needRuntime(ctx).
(2) c, err := rt.Clusters.GetCluster(ctx, in.ClusterID); fout via asNotFound(err) teruggeven. c.TenantID != who.TenantID:
ErrNotFound (nooit verklappen dat het cluster bij een … */
  export function openSession(a: { body: sqlconsole.OpenInput }): Promise<sqlconsole.SessionView> {
    return request<sqlconsole.SessionView>("POST", `/api/v1/databases/sqlconsole/sessions`, {  }, a.body);
  }
  /** POST /api/v1/databases/sqlconsole/sessions/{id}/query — Voert SQL uit in sessie {id}, alleen admin. in := req.Body. Stappen: (1) rt, err := needRuntime(ctx). (2) ValidateSQL(in.SQL):
fout ongewijzigd teruggeven (400). (3) info, ex, ok := rt.Sessions.Touch(req.ID, who, env.Now()); !ok: ErrNotFound (ook voor
een sessie van een andere gebruiker of tenant). … */
  export function runQuery(a: { id: string; body: sqlconsole.QueryInput }): Promise<sqlconsole.QueryResult> {
    return request<sqlconsole.QueryResult>("POST", `/api/v1/databases/sqlconsole/sessions/${encodeURIComponent(String(a.id))}/query`, {  }, a.body);
  }
  /** DELETE /api/v1/databases/sqlconsole/sessions/{id} — Sluit sessie {id} en ruimt de pool op, alleen admin. rt, err := needRuntime(ctx). info, closed := rt.Sessions.Close(req.ID, who).
Is closed: writeAudit(ctx, rt, who, BuildAuditInput(ActionClose, info, "", QueryResult{Status: StatusOK})). Onbekend, al gesloten of
van een andere gebruiker is geen fout… */
  export function closeSession(a: { id: string }): Promise<void> {
    return request<void>("DELETE", `/api/v1/databases/sqlconsole/sessions/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** GET /api/v1/databases/sqlconsole/history — Geschiedenis van de ingelogde admin voor één cluster, nieuwste eerst. items, err := env.Store.ListHistoryByUserCluster(ctx,
who.TenantID, who.ID, req.Cluster) (fout ongewijzigd teruggeven; items staan op ID oplopend). return PageHistory(items, req.After,
req.Limit), nil. Items is nooit nil. */
  export function listHistory(a: { cluster?: number; after?: number; limit?: number }): Promise<sqlconsole.HistoryPage> {
    return request<sqlconsole.HistoryPage>("GET", `/api/v1/databases/sqlconsole/history`, { cluster: a.cluster, after: a.after, limit: a.limit });
  }
}

export namespace storage {
  export interface DiskStorage {

  }
  export interface Usage {
    gebruikt: number;
    quotum: number;
  }
  export interface ObjectInfo {
    pad: string;
    versie: number;
    grootte: number;
    sha256: string;
    content_type: string;
    created_at: string;
  }
  export interface ListResult {
    items: storage.ObjectInfo[];
    total: number;
    limit: number;
    offset: number;
  }
}

export namespace tenants {
  export interface Tenant {
    id: number;
    name: string;
    slug: string;
    domain: string;
    status: string;
    created_at: string;
  }
  export interface CreateTenantRequest {
    Body: tenants.CreateTenantInput;
  }
  export interface ListTenantsRequest {
    Limit: number;
    Offset: number;
  }
  export interface GetTenantRequest {
    ID: number;
  }
  export interface UpdateTenantRequest {
    ID: number;
    Body: tenants.UpdateTenantInput;
  }
  export interface BlockTenantRequest {
    ID: number;
  }
  export interface UnblockTenantRequest {
    ID: number;
  }
  export interface FieldError {
    Fields: Record<string, string>;
  }
  export interface StubStore {

  }
  export interface CreateTenantInput {
    name: string;
    slug: string;
    domain: string;
  }
  export interface UpdateTenantInput {
    name?: string | null;
    domain?: string | null;
  }
  export interface TenantView {
    id: number;
    name: string;
    slug: string;
    domain: string;
    status: string;
    created_at: string;
  }
  export interface TenantPage {
    items: tenants.TenantView[];
    total: number;
    limit: number;
    offset: number;
  }
  export interface ContextInput {
    TokenTenantID: number;
    Role: string;
    Host: string;
    HeaderSlug: string;
    Now: string;
  }
  /** POST /api/v1/tenants — Maakt een tenant aan. Stappen: (1) requirePlatformAdmin(ctx, env, who) (access.go); fout teruggeven (ErrForbidden).
(2) fields = ValidateNewTenant(req.Body); bij fouten return FieldError{Fields: fields} (400, bv. "slug: ...").
(3) slug = NormalizeSlug(req.Body.Slug), domain = NormalizeDomain(req.Bod… */
  export function createTenant(a: { body: tenants.CreateTenantInput }): Promise<tenants.TenantView> {
    return request<tenants.TenantView>("POST", `/api/v1/tenants`, {  }, a.body);
  }
  /** GET /api/v1/tenants — Pagina van tenants. Stappen: (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) limit, offset, fields =
ValidatePaging(req.Limit, req.Offset); bij fouten return FieldError{Fields: fields}. (3) items = env.Store.ListTenant(ctx,
limit, offset), total = env.Store.CountTenant(ctx). (4) return… */
  export function listTenants(a: { limit?: number; offset?: number }): Promise<tenants.TenantPage> {
    return request<tenants.TenantPage>("GET", `/api/v1/tenants`, { limit: a.limit, offset: a.offset });
  }
  /** GET /api/v1/tenants/{id} — (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t = env.Store.GetTenant(ctx, req.ID) (ErrNotFound blijft
ErrNotFound). (3) return ToTenantView(t). */
  export function getTenant(a: { id: number }): Promise<tenants.TenantView> {
    return request<tenants.TenantView>("GET", `/api/v1/tenants/${encodeURIComponent(String(a.id))}`, {  });
  }
  /** PATCH /api/v1/tenants/{id} — Wijzigt naam en/of domein. Stappen: (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t =
env.Store.GetTenant(ctx, req.ID) (ErrNotFound blijft). (3) fields = ValidateTenantUpdate(req.Body); bij fouten return
FieldError{Fields: fields}. (4) Is req.Body.Domain gezet: d = NormalizeDomain(*r… */
  export function updateTenant(a: { id: number; body: tenants.UpdateTenantInput }): Promise<tenants.TenantView> {
    return request<tenants.TenantView>("PATCH", `/api/v1/tenants/${encodeURIComponent(String(a.id))}`, {  }, a.body);
  }
  /** POST /api/v1/tenants/{id}/block — Blokkeert een tenant. Stappen: (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t =
env.Store.GetTenant(ctx, req.ID) (ErrNotFound blijft). (3) CheckBlockable(t) (logic.go): fout teruggeven (ErrDefaultTenant,
de tenant blijft dan actief). (4) t.Status = StatusBlocked; env.Store.UpdateTen… */
  export function blockTenant(a: { id: number }): Promise<tenants.TenantView> {
    return request<tenants.TenantView>("POST", `/api/v1/tenants/${encodeURIComponent(String(a.id))}/block`, {  });
  }
  /** POST /api/v1/tenants/{id}/unblock — Heft de blokkade op. (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t = env.Store.GetTenant(ctx, req.ID)
(ErrNotFound blijft). (3) t.Status = StatusActive; env.Store.UpdateTenant(ctx, &t). (4) return ToTenantView(t). */
  export function unblockTenant(a: { id: number }): Promise<tenants.TenantView> {
    return request<tenants.TenantView>("POST", `/api/v1/tenants/${encodeURIComponent(String(a.id))}/unblock`, {  });
  }
}

export namespace testenv {
  export interface Config {
    URL: string;
    Admin: string;
    Password: string;
  }
}

export namespace users {
  export interface User {
    ID: number;
    Email: string;
    Password: string;
    Name: string;
    Role: string;
    Status: string;
    CreatedAt: string;
    UpdatedAt: string;
  }
}

export namespace ybcatalog {
  export interface Release {
    Version: string;
    URL: string;
  }
}
