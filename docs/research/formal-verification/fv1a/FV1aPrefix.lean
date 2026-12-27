import FV1a
namespace SIC.FV1a
set_option linter.unusedSimpArgs false
-- Explicit local prefix witnesses, independent of the huge ceiling.
theorem initial_host_cancel (cap : Int) :
    run cap 120 85 calibrate 0 1 = .failed .hostCancelled
      {budget := 0, cancelAt := 1, steps := 0, polls := 1,
       trace := [.poll none, .refused .hostCancelled]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,inDomain]

theorem simultaneous_root_cancel_and_zero_budget (cap : Int) :
    run cap 120 85 calibrate 0 2 = .failed (.cancelled workSpan)
      {budget := 0, cancelAt := 2, steps := 0, polls := 2,
       trace := [.poll none,.poll (some workSpan),.refused (.cancelled workSpan)]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,inDomain]

theorem zero_budget_no_cancel (cap : Int) :
    run cap 120 85 calibrate 0 0 = .failed (.budget workSpan)
      {budget := 0, cancelAt := 0, steps := 0, polls := 2,
       trace := [.poll none,.poll (some workSpan),.refused (.budget workSpan)]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,inDomain]

theorem right_operand_budget (cap : Int) :
    run cap 120 85 calibrate 4 0 = .failed (.budget demandSpan)
      {budget := 4, cancelAt := 0, steps := 4, polls := 8,
       trace := preArithmeticTrace.take 12 ++ [.refused (.budget demandSpan)]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,inDomain]

theorem right_operand_cancel_budget (cap : Int) :
    run cap 120 85 calibrate 4 8 = .failed (.cancelled demandSpan)
      {budget := 4, cancelAt := 8, steps := 4, polls := 8,
       trace := preArithmeticTrace.take 12 ++ [.refused (.cancelled demandSpan)]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,inDomain]

theorem cancelled_host_capture_small_cap :
    run 2001 120 85 calibrate 5 10 = .failed (.cancelled workSpan)
      {budget := 5, cancelAt := 10, steps := 5, polls := 10,
       trace := successTrace 35 |>.take 17 |>.append [.refused (.cancelled workSpan)]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,inDomain]

-- A discarded wide intermediate cannot be fused away: (cap-1)+1 then -1
-- must fail at the inner expression before reaching the enclosing operation.
def overflowBeforeDemotion : Work :=
  ⟨workSpan,returnSpan,.binary exprSpan .sub
    (.binary capacitySpan .add (.ref capacitySpan .capacity) (.literal demandSpan 1))
    (.literal demandSpan 1)⟩

theorem overflow_before_demotion_small_cap :
    run 2001 2000 0 overflowBeforeDemotion 20 0 =
      .failed (.ceiling capacitySpan)
      {budget := 20, cancelAt := 0, steps := 6, polls := 9,
       trace := [.poll none,.poll (some workSpan),.charge workSpan,
         .poll (some returnSpan),.charge returnSpan,.poll (some returnSpan),
         .poll (some exprSpan),.poll (some exprSpan),.charge exprSpan,.poll (some capacitySpan),.charge capacitySpan,
         .poll (some capacitySpan),.charge capacitySpan,.poll (some demandSpan),.charge demandSpan,
         .math demandSpan 1,.refused (.ceiling capacitySpan)]} := by
  simp [run,invoke,calibrate,Expr.source,eval,bindRun,pureRun,poll,charge,commitCharge,checked,applyBinary,emit,refuse,preArithmeticTrace,successTrace,overflowBeforeDemotion,inDomain]


#print axioms initial_host_cancel
#print axioms simultaneous_root_cancel_and_zero_budget
#print axioms zero_budget_no_cancel
#print axioms right_operand_budget
#print axioms right_operand_cancel_budget
#print axioms cancelled_host_capture_small_cap
#print axioms overflow_before_demotion_small_cap

end SIC.FV1a
