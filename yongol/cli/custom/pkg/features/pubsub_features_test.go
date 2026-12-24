//ff:func feature=features type=test control=sequence
//ff:what pubsubFeatures — 발행·구독 규칙 시험용 카탈로그(workflow op가 둘을 발행, webhook이 셋을 구독)
package features

import "testing"

// pubsubFeatures parses a catalog with publishes and topics for the rule
// tests: ExecuteWorkflow publishes workflow.executed and orphan.sent;
// webhook subscribes to workflow.executed twice (one with another
// message), to nobody.sent, with a bad handle, a handle that is an op, a
// duplicate handle and topic data and transaction keys.
func pubsubFeatures(t *testing.T) *Document {
	return mustParse(t, `tables:
  webhook_deliveries:
    name: 웹훅 전달
features:
  - id: workflow
    name: 워크플로
    desc: 워크플로
    ops:
      - op: ExecuteWorkflow
        path: POST /workflows/{id}/execute
        desc: 실행한다
        publish:
          - topic: workflow.executed
            message: {workflow_id: int64, status: string}
          - topic: orphan.sent
            message: {id: integer}
          - topic: ""
  - id: webhook
    name: 웹훅
    desc: 웹훅
    topics:
      - topic: workflow.executed
        handle: OnWorkflowExecuted
        message: {workflow_id: int64, status: string}
        data: {webhook_deliveries: C, ghosts: X}
      - topic: workflow.executed
        handle: Deliver
        message: {workflow_id: int64}
        transaction: true
      - topic: nobody.sent
        handle: ExecuteWorkflow
        transaction: false
      - topic: workflow.executed
        handle: OnWorkflowExecuted
        message: {workflow_id: int64, status: string}
      - topic: ""
        handle: ""
`)
}
