# Simulator experiments (paired A/B, positive = B better than A)

maps competition, drought, famine; ticks 500; 16 games per cell; 'B vs A' is the mean relative net-worth change of the candidate with its 95% bootstrap interval.

## E2: price: rival/rating weight (A = 1.0), B = 0.5

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: -2.4% [-4.5%, -0.3%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: -1.9% [-3.2%, -0.7%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: -0.9% [-2.2%, +0.3%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: +0.0% [-1.0%, +0.9%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -5.0% [-8.3%, -1.5%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: -4.8% [-11.1%, +3.5%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E2-0.5.csv
```

## E4b: cover before 3 rounds of data, share of ceiling (A = 0.05), B = 0.0

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: -2.1% [-7.8%, +1.3%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.6% [+0.1%, +1.3%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.1% [-0.5%, +0.8%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: +0.5% [-0.6%, +2.1%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -0.3% [-1.0%, +0.0%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: -0.5% [-1.4%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E4b-0.0.csv
```

## E4b: cover before 3 rounds of data, share of ceiling (A = 0.05), B = 0.2

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: -2.9% [-7.0%, -0.5%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: -1.9% [-4.5%, -0.1%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: -1.4% [-4.5%, +0.5%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.5% [-2.4%, +1.0%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -0.4% [-19.6%, +17.9%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +1.0% [+0.0%, +3.1%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E4b-0.2.csv
```

## E5: overbid on contested drills (A = 0), B = 0.5

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +1.8% [+0.4%, +3.3%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.2% [-0.9%, +1.3%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: -2.3% [-3.5%, -1.2%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -2.6% [-3.6%, -1.7%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -3.7% [-8.9%, +1.6%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +3.1% [-4.3%, +11.1%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E5-0.5.csv
```

## E6: shelf buffer in ticks of sales (A = 1.0), B = 0.5

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +1.5% [+0.1%, +3.0%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +1.2% [+0.4%, +2.2%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.4% [-0.5%, +1.1%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.1% [-0.7%, +0.4%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +3.6% [-0.2%, +8.4%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +1.3% [-1.4%, +3.9%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E6-0.5.csv
```

## E6: shelf buffer in ticks of sales (A = 1.0), B = 1.5

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +1.6% [-0.7%, +4.0%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +1.0% [+0.1%, +2.1%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.4% [-0.2%, +1.2%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: +0.4% [-0.6%, +1.4%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +0.1% [-5.7%, +5.4%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +0.9% [-3.3%, +6.9%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E6-1.5.csv
```

## E6b: longest contract signed (A = 40), B = 30

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +1.4% [-0.4%, +3.3%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +1.0% [+0.2%, +1.7%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.7% [-0.7%, +1.8%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: +0.7% [-0.7%, +2.2%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +1.5% [-2.9%, +6.6%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: -0.4% [-4.4%, +4.5%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E6b-30.csv
```

## E6b: longest contract signed (A = 40), B = 50

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +0.5% [-0.9%, +1.8%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +1.1% [+0.1%, +2.2%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.5% [-0.2%, +1.0%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.2% [-1.0%, +0.5%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -0.8% [-6.4%, +3.7%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +4.8% [+0.1%, +11.7%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E6b-50.csv
```

## E6b: longest contract signed (A = 40), B = 100

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +0.5% [-0.9%, +1.8%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +1.1% [+0.1%, +2.2%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.5% [-0.2%, +1.0%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.2% [-1.0%, +0.5%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -0.8% [-6.4%, +3.7%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +4.8% [+0.1%, +11.7%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E6b-100.csv
```

## E2b: price re-optimisation period (A = 3), B = 1

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +1.4% [+0.2%, +3.0%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.5% [-0.1%, +1.1%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.2% [-0.2%, +0.6%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: +0.4% [-0.0%, +0.9%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +1.9% [-2.0%, +6.8%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +2.2% [-1.1%, +6.4%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E2b-1.csv
```

## E2b: price re-optimisation period (A = 3), B = 6

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +0.4% [-0.0%, +0.8%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.5% [-0.3%, +1.3%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.0% [-0.3%, +0.3%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: +0.5% [-0.0%, +1.2%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +1.6% [-2.4%, +6.1%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +3.1% [-1.9%, +10.4%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E2b-6.csv
```

## E2c: price rollout horizon (A = 400), B = 150

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: -1.7% [-4.3%, +0.7%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.2% [-1.2%, +1.9%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: -0.2% [-1.1%, +0.6%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.3% [-1.2%, +0.7%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -5.9% [-10.9%, -1.0%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: -1.3% [-9.1%, +8.6%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E2c-150.csv
```

## E2c: price rollout horizon (A = 400), B = 500

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +0.2% [-0.3%, +1.1%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.6% [-0.3%, +1.5%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +0.4% [-0.1%, +0.9%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.4% [-1.3%, +0.3%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +1.4% [-2.1%, +5.7%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +2.8% [-5.6%, +13.6%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E2c-500.csv
```

## E7: reserve for working capital in the auction, ticks (A = 8), B = 4

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +0.2% [-9.4%, +12.4%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: +0.2% [-0.4%, +0.8%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: +3.9% [+0.9%, +7.5%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -0.1% [-3.6%, +3.1%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: +0.3% [-3.9%, +4.8%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: +0.8% [-5.2%, +8.6%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E7-4.csv
```

## E7: reserve for working capital in the auction, ticks (A = 8), B = 15

```
competition  mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  1.57  DNQ 0  | B vs A: +0.2% [-9.3%, +10.2%] DNQ(B) 0
competition  smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival  2.13  DNQ 0  | B vs A: -3.0% [-6.8%, +0.0%] DNQ(B) 0
drought      mixed  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 30.16  DNQ 0  | B vs A: -4.6% [-8.9%, -1.1%] DNQ(B) 0
drought      smart  T=500   dpc=1.50  games  16  wins  16  mean rank  1.00  worth/best-rival 8100.60  DNQ 0  | B vs A: -4.0% [-7.4%, -1.1%] DNQ(B) 0
famine       mixed  T=500   dpc=1.50  games  16  wins   6  mean rank  1.75  worth/best-rival  1.06  DNQ 0  | B vs A: -3.3% [-18.8%, +6.9%] DNQ(B) 0
famine       smart  T=500   dpc=1.50  games  16  wins   4  mean rank  2.19  worth/best-rival  0.77  DNQ 0  | B vs A: -1.9% [-18.0%, +9.1%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/exp500/E7-15.csv
```

