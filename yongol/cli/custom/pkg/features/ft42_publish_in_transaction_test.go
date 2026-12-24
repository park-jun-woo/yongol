//ff:func feature=features type=test control=sequence
//ff:what FTV-030 — publish와 C·U·D가 함께 있고 transaction: false가 없는 op만 찾는다(R만, transaction: false, publish 없음은 넘어간다)
package features

import (
	"strings"
	"testing"
)

func TestFt42PublishInTransaction(t *testing.T) {
	doc := mustParse(t, `features:
  - id: workflow
    name: 워크플로
    ops:
      - op: ExecuteWorkflow
        path: POST /workflows/{id}/execute
        data: {workflows: RU}
        publish:
          - {topic: workflow.executed, message: {workflow_id: int64}}
      - op: NotifyWorkflow
        path: POST /workflows/{id}/notify
        data: {workflows: R}
        publish:
          - {topic: workflow.executed, message: {workflow_id: int64}}
      - op: RetryWorkflow
        path: POST /workflows/{id}/retry
        data: {workflows: U}
        transaction: false
        publish:
          - {topic: workflow.executed, message: {workflow_id: int64}}
      - op: UpdateWorkflow
        path: PUT /workflows/{id}
        data: {workflows: U}
`)
	got := ft42PublishInTransaction(doc)
	expectFindings(t, got, "features[0].ops[0].publish")
	if !strings.Contains(got[0].Message, `op "ExecuteWorkflow" publishes and writes`) {
		t.Errorf("message: %s", got[0].Message)
	}
}
