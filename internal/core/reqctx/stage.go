package reqctx

type Stage uint8

const (
	StageAuth Stage = iota
	StageReadBody
	StageParse
	StageAdmission  // pre-call hooks: model access, budget
	StageRouting    // credential, price and provider picked
	StageUpstream   // provider response headers arrived
	StageFirstToken // first stream chunk sent to the client
	NumStages
)

var StageNames = [NumStages]string{"auth", "read_body", "parse", "admission", "routing", "upstream", "first_token"}
