package apperror

// 複数のコンテキストが返すエラーコード。Frontend が分岐に使う安定した識別子なので、
// 文字列を直書きせずに定数を使い、表記の揺れを防ぐ。1つのコンテキストだけが返すコードは、
// そのコンテキストの中に置く。
const (
	// CodeAuthOwnerRequired は貸し手だけに許した操作を、それ以外の人が依頼したことを示す。
	CodeAuthOwnerRequired = "auth.owner_required"
	// CodeBorrowerNotFound は借り手が存在しないか、呼び出し元が操作できないことを示す。
	CodeBorrowerNotFound = "borrower.not_found"
	// CodeInstanceNotFound は VM が存在しないか、呼び出し元が操作できないことを示す。
	CodeInstanceNotFound = "instance.not_found"
	// CodeLendingInactive は貸出が有効でないため、借り手の資源を変更できないことを示す。
	CodeLendingInactive = "lending.inactive"
	// CodeLendingNotFound は貸出が存在しないか、呼び出し元が操作できないことを示す。
	CodeLendingNotFound = "lending.not_found"
	// CodeOperationNotFound は Operation が存在しないか、呼び出し元が見られないことを示す。
	CodeOperationNotFound = "operation.not_found"
	// CodeIdempotencyMismatch は冪等キーが別の内容の依頼で使われたことを示す。
	CodeIdempotencyMismatch = "request.idempotency_mismatch"
	// CodeNotImplemented は契約にある操作を、必要な保存先や外部の仕組みがつながるまで実行できないことを示す。
	CodeNotImplemented = "api.not_implemented"
)
