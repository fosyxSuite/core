package operations

import (
	"strconv"
	"strings"
	"time"
)

// CanStepTransition: PENDING→RUNNING|SKIPPED; RUNNING→DONE|FAILED|PENDING (PENDING = hervat na herstart).
// DONE, FAILED en SKIPPED zijn eindstatussen. Onbekende status → false.
func CanStepTransition(from, to string) bool {
	switch from {
	case OpPending:
		return to == OpRunning || to == StepSkipped
	case OpRunning:
		return to == OpDone || to == OpFailed || to == OpPending
	default:
		return false
	}
}

// CheckStepTransition geeft nil als CanStepTransition true is, anders ErrInvalidTransition.
func CheckStepTransition(from, to string) error {
	if CanStepTransition(from, to) {
		return nil
	}
	return ErrInvalidTransition
}

// CheckOpTransition: operatie PENDING→RUNNING|FAILED; RUNNING→DONE|FAILED. Verder niets. Fout is ErrInvalidTransition.
// (Opnieuw proberen van FAILED naar RUNNING gaat via PlanRetry, niet hierlangs.)
func CheckOpTransition(from, to string) error {
	switch from {
	case OpPending:
		if to == OpRunning || to == OpFailed {
			return nil
		}
	case OpRunning:
		if to == OpDone || to == OpFailed {
			return nil
		}
	}
	return ErrInvalidTransition
}

// ProgressPercent = (aantal DONE of SKIPPED stappen) * 100 / aantal stappen (naar beneden). Geen stappen → 0.
func ProgressPercent(steps []OpStep) int {
	if len(steps) == 0 {
		return 0
	}
	n := 0
	for _, s := range steps {
		if s.Status == OpDone || s.Status == StepSkipped {
			n++
		}
	}
	return n * 100 / len(steps)
}

// NextPending geeft de stap met de laagste Seq met status PENDING en true; geen → OpStep{} en false.
func NextPending(steps []OpStep) (OpStep, bool) {
	var next OpStep
	found := false
	for _, s := range steps {
		if s.Status == OpPending && (!found || s.Seq < next.Seq) {
			next = s
			found = true
		}
	}
	return next, found
}

// FinalStatus: een stap FAILED → OpFailed; alle stappen DONE of SKIPPED (en minstens één) → OpDone; anders OpRunning.
func FinalStatus(steps []OpStep) string {
	if len(steps) == 0 {
		return OpRunning
	}
	all := true
	for _, s := range steps {
		if s.Status == OpFailed {
			return OpFailed
		}
		if s.Status != OpDone && s.Status != StepSkipped {
			all = false
		}
	}
	if all {
		return OpDone
	}
	return OpRunning
}

// DecideRecovery bepaalt wat na een herstart met een operatie moet gebeuren.
// Status niet RUNNING → {RecoverNone}. Een RUNNING-stap: hervatbaar → {RecoverResume, Seq}; anders
// {RecoverFail, Seq, "stap <Seq> (<Name>) onderbroken door herstart, niet hervatbaar"}.
// Geen RUNNING-stap maar wel een PENDING-stap → {RecoverResume, 0}. Anders {RecoverNone}.
func DecideRecovery(op Operation, steps []OpStep) Recovery {
	if op.Status != OpRunning {
		return Recovery{Action: RecoverNone}
	}
	for _, s := range steps {
		if s.Status != OpRunning {
			continue
		}
		if s.Resumable {
			return Recovery{Action: RecoverResume, StepSeq: s.Seq}
		}
		reason := "stap " + strconv.Itoa(s.Seq) + " (" + s.Name + ") onderbroken door herstart, niet hervatbaar"
		return Recovery{Action: RecoverFail, StepSeq: s.Seq, Reason: reason}
	}
	for _, s := range steps {
		if s.Status == OpPending {
			return Recovery{Action: RecoverResume}
		}
	}
	return Recovery{Action: RecoverNone}
}

// ClampLimit: n<=0 → DefaultLimit; n>MaxLimit → MaxLimit; anders n.
func ClampLimit(n int) int {
	if n <= 0 {
		return DefaultLimit
	}
	if n > MaxLimit {
		return MaxLimit
	}
	return n
}

// ParseLimit zet de querywaarde om: leeg of ongeldig → DefaultLimit, anders ClampLimit.
func ParseLimit(raw string) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return DefaultLimit
	}
	return ClampLimit(n)
}

// ParseStep zet de querywaarde step om naar een stapnummer; leeg, ongeldig of <= 0 → 0 (geen filter).
func ParseStep(raw string) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// RetentionDays leest de bewaartermijn in dagen uit raw; leeg, ongeldig of <= 0 → LogRetentionDays.
func RetentionDays(raw string) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return LogRetentionDays
	}
	return n
}

// OwnedBy is true als de operatie bij de tenant hoort.
func OwnedBy(op Operation, tenantID int64) bool {
	return op.TenantID == tenantID
}

// PageLogs geeft logregels met ID > after (leeg = vanaf het begin), alleen van stap step als step > 0, in de volgorde
// van de invoer (op ID oplopend), maximaal ClampLimit(limit). Next = ID van de laatste teruggegeven regel als er nog
// meer passende regels zijn, anders "". Items is nooit nil.
func PageLogs(logs []OpLog, step int, after string, limit int) LogPage {
	limit = ClampLimit(limit)
	page := LogPage{Items: []LogView{}}
	for _, l := range logs {
		if after != "" && l.ID <= after {
			continue
		}
		if step > 0 && l.StepSeq != step {
			continue
		}
		if len(page.Items) >= limit {
			page.Next = page.Items[len(page.Items)-1].ID
			break
		}
		page.Items = append(page.Items, LogView{ID: l.ID, StepSeq: l.StepSeq, Level: l.Level, Message: l.Message, CreatedAt: l.CreatedAt})
	}
	return page
}

// ToOperationView zet Operation om naar OperationView.
func ToOperationView(op Operation) OperationView {
	return OperationView{
		ID: op.ID, ClusterID: op.ClusterID, Type: op.Type, Status: op.Status, Reason: op.Reason,
		Progress: op.Progress, CreatedAt: op.CreatedAt, UpdatedAt: op.UpdatedAt,
	}
}

// ToStepViews zet stappen om naar StepViews (volgorde van de invoer); LastLog is het Message van de laatste log
// (hoogste ID) met StepSeq == stap.Seq, anders "". Nooit nil.
func ToStepViews(steps []OpStep, logs []OpLog) []StepView {
	out := make([]StepView, 0, len(steps))
	lastID := map[int]string{}
	lastMsg := map[int]string{}
	for _, l := range logs {
		if id, ok := lastID[l.StepSeq]; !ok || l.ID > id {
			lastID[l.StepSeq] = l.ID
			lastMsg[l.StepSeq] = l.Message
		}
	}
	for _, s := range steps {
		out = append(out, StepView{Seq: s.Seq, Name: s.Name, Status: s.Status, Resumable: s.Resumable, LastLog: lastMsg[s.Seq]})
	}
	return out
}

// BuildDetail combineert operatie, stappen en logs tot OperationDetail.
func BuildDetail(op Operation, steps []OpStep, logs []OpLog) OperationDetail {
	return OperationDetail{OperationView: ToOperationView(op), Steps: ToStepViews(steps, logs)}
}

// ShouldPurgeLog is true als created strikt ouder is dan now minus retention.
func ShouldPurgeLog(created, now time.Time, retention time.Duration) bool {
	return created.Before(now.Add(-retention))
}

// PlanRetry bepaalt de nieuwe toestand voor 'Opnieuw proberen'; schrijft niets en wijzigt de invoer niet.
// Is op.Status niet OpFailed, of heeft geen enkele stap status FAILED: geef Operation{}, OpStep{}, ErrInvalidTransition.
// Anders: kies de FAILED-stap met de laagste Seq; geef (1) een kopie van op met Status OpRunning, Reason "",
// Progress ProgressPercent(steps) en UpdatedAt now, en (2) een kopie van die stap met Status OpPending en UpdatedAt now.
// DONE- en SKIPPED-stappen blijven zoals ze zijn (de aanroeper schrijft alleen de teruggegeven stap).
func PlanRetry(op Operation, steps []OpStep, now time.Time) (Operation, OpStep, error) {
	if op.Status != OpFailed {
		return Operation{}, OpStep{}, ErrInvalidTransition
	}
	idx := -1
	for i, s := range steps {
		if s.Status == OpFailed && (idx == -1 || s.Seq < steps[idx].Seq) {
			idx = i
		}
	}
	if idx == -1 {
		return Operation{}, OpStep{}, ErrInvalidTransition
	}
	newOp := op
	newOp.Status = OpRunning
	newOp.Reason = ""
	newOp.Progress = ProgressPercent(steps)
	newOp.UpdatedAt = now
	newStep := steps[idx]
	newStep.Status = OpPending
	newStep.UpdatedAt = now
	return newOp, newStep, nil
}
