-- +goose Up
-- +goose StatementBegin
INSERT INTO courses (id, name, description) VALUES
(1, 'Go Programming Language Fundamentals', 'A comprehensive introduction to Go, covering its static type system, interfaces, error handling idioms, and built-in concurrency primitives for building reliable backend software.'),
(2, 'PostgreSQL and Relational Database Engineering', 'In-depth study of relational data modeling, normalization forms, ACID transactions, B-tree indexing, and query execution plans in PostgreSQL.'),
(3, 'Building Production REST APIs with Gin and GORM', 'Practical guide to designing maintainable HTTP APIs in Go using the Gin web framework, GORM ORM, structured logging, centralized error handling, and OpenAPI documentation.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO chapters (id, name, description, sort_order, course_id) VALUES
(1, 'Types, Packages, and Error Handling', 'Core language syntax, module layout, value vs pointer semantics, and explicit error propagation in Go.', 1, 1),
(2, 'Concurrency with Goroutines and Channels', 'Lightweight concurrent execution, channel synchronization, select statements, and context cancellation.', 2, 1),
(3, 'Relational Modeling and Schema Design', 'Designing normalized tables, primary and foreign keys, constraints, and schema evolution with migrations.', 1, 2),
(4, 'Indexing and Query Performance', 'Understanding sequential scans vs index scans, composite B-tree indexes, and reading EXPLAIN ANALYZE output.', 2, 2),
(5, 'HTTP Routing and Middleware Pipelines', 'Structuring Gin routers, request binding, validation, and cross-cutting middleware for logging and error recovery.', 1, 3),
(6, 'Data Persistence with GORM', 'Mapping Go structs to PostgreSQL tables, preloading associations, and handling record-not-found errors.', 2, 3)
ON CONFLICT (id) DO NOTHING;

INSERT INTO lessons (id, name, description, content, sort_order, chapter_id) VALUES
(1, 'Go Modules and Package Organization', 'How Go organizes workspaces, modules, and exported identifiers.',
'Go organizes code into packages, where each directory corresponds to a single package. A module is a collection of related Go packages versioned together and defined by a go.mod file at the repository root. Identifiers starting with an uppercase letter are exported and visible to external packages, while lowercase identifiers remain package-private. Standard project layouts place application entry points in main.go or cmd/ and keep domain models, repositories, services, and HTTP handlers inside internal/ so external modules cannot import internal implementation details.',
1, 1),

(2, 'Idiomatic Error Handling with errors.Is and errors.As', 'Propagating, wrapping, and inspecting errors across architectural layers.',
'Unlike languages that rely on exceptions, Go treats errors as explicit return values that implement the built-in error interface. Wrapping errors with fmt.Errorf using the %w verb preserves the underlying error chain while adding contextual information at each layer. Callers inspect wrapped errors safely using errors.Is for sentinel values and errors.As for concrete custom error types, ensuring reliable branching without brittle string comparisons.',
2, 1),

(3, 'Goroutines and Cooperative Scheduling', 'Spawning lightweight concurrent tasks managed by the Go runtime scheduler.',
'A goroutine is a lightweight execution thread managed by the Go runtime rather than directly by the operating system kernel. Starting with a small, dynamically growing stack of just a few kilobytes, thousands of goroutines can run concurrently multiplexed onto a smaller pool of OS threads via the M:N scheduler. Prefixing a function call with the go keyword schedules it asynchronously, while sync.WaitGroup or channels coordinate completion before the parent function returns.',
1, 2),

(4, 'Channels, Select, and Context Cancellation', 'Communicating safely between goroutines and enforcing timeouts.',
'Go encourages sharing memory by communicating over typed channels rather than protecting shared state with locks everywhere. Unbuffered channels synchronize sender and receiver on every exchange, whereas buffered channels decouple them up to a fixed capacity. Combining channels with the select statement allows a goroutine to wait on multiple communication operations simultaneously, and passing context.Context as the first argument enables clean cancellation and deadline propagation across service boundaries.',
2, 2),

(5, 'Normalization and Referential Integrity', 'Applying First through Third Normal Form and foreign key constraints.',
'Relational schema design aims to eliminate redundant data and update anomalies by organizing attributes around entities and their relationships. First Normal Form requires atomic column values, Second Normal Form removes partial dependencies on composite keys, and Third Normal Form eliminates transitive dependencies between non-key columns. Enforcing FOREIGN KEY constraints with ON DELETE CASCADE or RESTRICT guarantees referential integrity at the database engine level even when multiple services access the database.',
1, 3),

(6, 'Database Migrations and Version Control', 'Managing incremental schema changes safely across environments.',
'Evolving a production database requires deterministic, versioned migration scripts rather than manual ad-hoc DDL statements. Tools like Goose track applied migrations in a dedicated metadata table (goose_db_version) and execute pending SQL scripts in strict numerical order inside transactions. Each migration file defines both an Up section for applying changes and a Down section for rolling back, ensuring reproducible schemas across developer machines, CI pipelines, and production clusters.',
2, 3),

(7, 'B-Tree Indexes and Selectivity', 'How PostgreSQL accelerates lookups, joins, and range queries.',
'By default, PostgreSQL stores table rows in heap pages with no guaranteed physical order, meaning an unindexed filter must perform a sequential scan across every page. A B-tree index maintains a balanced, sorted tree mapping indexed column values to physical tuple locations, reducing lookup complexity from linear to logarithmic time. Foreign key columns such as course_id and chapter_id are prime candidates for indexing because join operations and filtered queries frequently look up child rows by parent ID.',
1, 4),

(8, 'Analyzing Queries with EXPLAIN ANALYZE', 'Measuring actual execution time, row estimates, and scan strategies.',
'The EXPLAIN ANALYZE statement executes a SQL query and prints the planner tree alongside real timing and row count statistics. Comparing estimated rows against actual rows reveals stale table statistics that can be refreshed with ANALYZE or autovacuum. Inspecting whether the planner chose an Index Scan, Bitmap Heap Scan, or Sequential Scan helps engineers verify that indexes are utilized effectively and detect N+1 query patterns early.',
2, 4),

(9, 'Gin Middleware and Request Lifecycle', 'Building composable middleware for structured logging and panic recovery.',
'Gin processes incoming HTTP requests through an ordered chain of middleware handlers before invoking the final route handler. Calling c.Next() passes control downstream and resumes execution on the return path, making middleware ideal for measuring request latency, recording HTTP status codes with Logrus, and recovering from unexpected panics via defer recover(). Keeping cross-cutting concerns in middleware keeps endpoint handlers concise and focused solely on HTTP input and output.',
1, 5),

(10, 'Centralized Error Handling via Context Errors', 'Delegating error-to-HTTP-status mapping from handlers to middleware.',
'Duplicating error response formatting in every HTTP handler leads to inconsistent payloads and scattered status-code logic. In Gin, handlers can attach any validation, domain, or infrastructure error to the request context with c.Error(err) and return immediately without writing a response body. A centralized error-handling middleware running after c.Next() inspects c.Errors, maps typed application errors or sentinel errors to appropriate HTTP codes such as 400, 404, or 500, and serializes a uniform JSON error payload.',
2, 5),

(11, 'GORM Models, Associations, and Preloading', 'Defining relational structs and avoiding N+1 queries with Preload.',
'GORM maps Go structs to relational tables using struct field conventions and tags such as primaryKey, column, foreignKey, and constraint. When loading parent records like Course alongside nested Chapters and Lessons, GORM executes explicit Preload queries rather than issuing one query per child record. Ordering preloaded relations with custom query callbacks ensures deterministic presentation order across API responses.',
1, 6),

(12, 'Repository Abstraction and Unit Testing with Mocks', 'Decoupling business logic from SQL drivers for fast, isolated tests.',
'Wrapping GORM operations behind clean repository interfaces enables the service layer to depend on abstractions rather than concrete database connections. During unit testing, tools like Mockery and Testify generate mock implementations of repository and service interfaces, allowing developers to verify business rules, validation checks, and error propagation in milliseconds without spinning up a live PostgreSQL instance.',
2, 6)
ON CONFLICT (id) DO NOTHING;

SELECT setval('courses_id_seq', COALESCE((SELECT MAX(id) FROM courses), 1));
SELECT setval('chapters_id_seq', COALESCE((SELECT MAX(id) FROM chapters), 1));
SELECT setval('lessons_id_seq', COALESCE((SELECT MAX(id) FROM lessons), 1));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM lessons WHERE id BETWEEN 1 AND 12;
DELETE FROM chapters WHERE id BETWEEN 1 AND 6;
DELETE FROM courses WHERE id BETWEEN 1 AND 3;
-- +goose StatementEnd
