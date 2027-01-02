import FV1j
open SIC.FV1j
theorem cert0_0 : compile (.constant (SIC.FV1f.span 135 7 17 140 7 22) false) = (.tick (SIC.FV1f.span 135 7 17 140 7 22) (.literal false)) := by decide
theorem cert0_1 : compile (.constant (SIC.FV1f.span 219 11 17 223 11 21) true) = (.tick (SIC.FV1f.span 219 11 17 223 11 21) (.literal true)) := by decide
theorem cert1_0 : compile (.atom (SIC.FV1f.span 155 7 17 161 7 23) 155) = (.tick (SIC.FV1f.span 155 7 17 161 7 23) (.atom 155)) := by decide
theorem cert1_1 : compile (.atom (SIC.FV1f.span 349 12 17 355 12 23) 349) = (.tick (SIC.FV1f.span 349 12 17 355 12 23) (.atom 349)) := by decide
theorem cert2_0 : compile (.either (SIC.FV1f.span 213 7 17 237 7 41) (.atom (SIC.FV1f.span 213 7 17 214 7 18) 213) (.both (SIC.FV1f.span 218 7 22 237 7 41) (.atom (SIC.FV1f.span 219 7 23 220 7 24) 219) (.atom (SIC.FV1f.span 225 7 29 236 7 40) 225))) = (.tick (SIC.FV1f.span 213 7 17 237 7 41) (.choose (.tick (SIC.FV1f.span 213 7 17 214 7 18) (.atom 213)) (.literal true) (.tick (SIC.FV1f.span 218 7 22 237 7 41) (.choose (.tick (SIC.FV1f.span 219 7 23 220 7 24) (.atom 219)) (.tick (SIC.FV1f.span 225 7 29 236 7 40) (.atom 225)) (.literal false))))) := by decide
theorem cert2_1 : compile (.both (SIC.FV1f.span 396 11 17 403 11 24) (.atom (SIC.FV1f.span 396 11 17 397 11 18) 396) (.atom (SIC.FV1f.span 402 11 23 403 11 24) 402)) = (.tick (SIC.FV1f.span 396 11 17 403 11 24) (.choose (.tick (SIC.FV1f.span 396 11 17 397 11 18) (.atom 396)) (.tick (SIC.FV1f.span 402 11 23 403 11 24) (.atom 402)) (.literal false))) := by decide
theorem cert3_0 : compile (.either (SIC.FV1f.span 175 7 17 181 7 23) (.atom (SIC.FV1f.span 175 7 17 176 7 18) 175) (.atom (SIC.FV1f.span 180 7 22 181 7 23) 180)) = (.tick (SIC.FV1f.span 175 7 17 181 7 23) (.choose (.tick (SIC.FV1f.span 175 7 17 176 7 18) (.atom 175)) (.literal true) (.tick (SIC.FV1f.span 180 7 22 181 7 23) (.atom 180)))) := by decide
theorem cert3_1 : compile (.negate (SIC.FV1f.span 440 17 17 448 17 25) (.atom (SIC.FV1f.span 444 17 21 448 17 25) 444)) = (.tick (SIC.FV1f.span 440 17 17 448 17 25) (.negate (.tick (SIC.FV1f.span 444 17 21 448 17 25) (.atom 444)))) := by decide
#print axioms cert0_0
#print axioms cert0_1
#print axioms cert1_0
#print axioms cert1_1
#print axioms cert2_0
#print axioms cert2_1
#print axioms cert3_0
#print axioms cert3_1
