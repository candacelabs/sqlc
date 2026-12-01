-- name: PutJob :one
INSERT INTO jobs (id, state, previous, workflow_state)
VALUES ($1, $2, $3, $4)
RETURNING id, state, previous, workflow_state;

-- name: GetJob :one
SELECT * FROM jobs WHERE id = $1;

-- name: CastJobTypes :one
SELECT $1::job_counts AS counts,
       $2::score AS grade,
       $3::main.chosen_mood AS state,
       $4::workflow.mood AS workflow_state;

-- name: CompareWorkflowState :many
SELECT id FROM jobs WHERE workflow_state = $1;

-- name: GetStates :one
SELECT states FROM jobs WHERE id = $1;
