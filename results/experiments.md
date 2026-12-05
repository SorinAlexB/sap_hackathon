# Simulator experiments (paired A/B, positive = B better than A)

maps competition, drought, famine; ticks 50,300,1800; 12 games per cell; 'B vs A' is the mean relative net-worth change of the candidate with its 95% bootstrap interval.

## E1: cancel one tick before expiry (A = on, B = off), B = False

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -4.3% [-6.0%, -2.1%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -5.0% [-5.9%, -4.1%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -10.2% [-10.8%, -9.6%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -6.3% [-7.3%, -5.1%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -5.6% [-7.8%, -3.4%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -9.7% [-10.3%, -9.1%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -1.4% [-2.8%, +0.3%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -3.9% [-4.9%, -2.9%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -11.1% [-11.8%, -10.5%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -1.0% [-3.4%, +1.5%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -4.3% [-5.4%, -3.2%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -11.6% [-12.1%, -11.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -2.4% [-8.0%, +3.5%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -0.2% [-3.5%, +3.2%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -10.2% [-13.8%, -6.6%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +4.4% [-12.5%, +22.3%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -3.4% [-6.8%, +0.5%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -9.5% [-13.3%, -5.9%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E1-False.csv
```

## E2: price: rival/rating weight (A = 1.0), B = 0.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -14.7% [-20.7%, -8.5%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -7.0% [-10.3%, -4.1%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.2% [-0.2%, +0.7%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -10.6% [-14.9%, -6.4%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -5.1% [-8.1%, -2.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -0.4% [-1.1%, +0.3%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -4.6% [-8.2%, -1.5%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -1.1% [-2.5%, +0.1%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +1.7% [+0.6%, +2.7%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.4% [-2.1%, +3.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -1.2% [-2.4%, -0.1%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +1.6% [+0.8%, +2.4%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -20.8% [-28.2%, -13.3%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -5.1% [-9.5%, -0.6%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -3.9% [-7.0%, -0.7%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -23.6% [-41.5%, -3.2%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -13.2% [-17.6%, -8.8%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.3% [-3.4%, +4.1%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E2-0.0.csv
```

## E2: price: rival/rating weight (A = 1.0), B = 0.5

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -8.8% [-13.0%, -4.8%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -2.4% [-3.4%, -1.4%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -0.3% [-0.5%, -0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -3.6% [-5.6%, -1.6%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -1.3% [-2.7%, -0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.1% [-0.3%, +0.3%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -0.1% [-2.1%, +2.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +1.0% [+0.1%, +2.0%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.5% [+0.1%, +1.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.6% [-1.3%, +2.6%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.3% [-0.4%, +0.9%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.5% [-0.0%, +1.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -4.8% [-11.9%, +3.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +3.1% [-1.6%, +8.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +1.4% [-1.1%, +4.8%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +13.7% [-7.6%, +37.3%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +5.6% [-3.8%, +16.2%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +1.5% [-1.3%, +4.3%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E2-0.5.csv
```

## E4: late-jump cover multiplier Aggr (A = 1.25), B = 0.6

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4-0.6.csv
```

## E4: late-jump cover multiplier Aggr (A = 1.25), B = 2.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4-2.0.csv
```

## E4: late-jump cover multiplier Aggr (A = 1.25), B = 4.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4-4.0.csv
```

## E4b: cover before 3 rounds of data, share of ceiling (A = 0.05), B = 0.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -0.3% [-1.6%, +1.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -0.7% [-2.2%, +0.1%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +2.7% [+0.4%, +6.7%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -0.1% [-0.3%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.1% [-0.2%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +7.7% [+0.4%, +22.2%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +1.2% [-0.1%, +3.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -0.0% [-0.7%, +0.8%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.4% [+0.2%, +0.7%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +2.2% [-1.0%, +5.5%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +1.0% [-0.7%, +3.8%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.5% [+0.2%, +0.8%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +0.1% [+0.0%, +0.2%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -0.0% [-0.1%, +0.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -0.2% [-0.5%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +2.3% [+0.0%, +7.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.3% [+0.0%, +0.9%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -0.2% [-0.5%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4b-0.0.csv
```

## E4b: cover before 3 rounds of data, share of ceiling (A = 0.05), B = 0.2

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -4.5% [-12.2%, +0.3%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -4.9% [-12.1%, -0.4%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -3.4% [-7.6%, -0.9%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -1.4% [-4.1%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -1.6% [-5.4%, +0.7%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -4.7% [-10.9%, -1.2%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +0.8% [+0.1%, +1.7%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -0.1% [-0.6%, +0.4%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -2.9% [-6.4%, -0.7%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.4% [-0.7%, +1.9%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -0.5% [-1.3%, +0.2%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -1.4% [-2.2%, -0.6%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +11.7% [-9.7%, +36.7%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +9.6% [-2.5%, +21.9%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +2.7% [-3.1%, +8.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -0.3% [-0.9%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -0.4% [-1.3%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.2% [+0.0%, +0.5%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4b-0.2.csv
```

## E4b: cover before 3 rounds of data, share of ceiling (A = 0.05), B = 0.5

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +6.2% [-0.2%, +13.3%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +4.0% [-0.9%, +10.2%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -6.9% [-12.7%, -2.1%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -3.4% [-10.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -3.0% [-9.3%, +0.3%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -11.5% [-19.8%, -5.1%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -1.8% [-6.7%, +1.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -2.7% [-7.8%, +0.1%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -6.5% [-11.3%, -2.5%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -2.4% [-5.3%, -0.2%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -2.0% [-5.2%, +0.0%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -7.1% [-11.9%, -3.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +12.3% [-8.7%, +36.9%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +9.8% [-2.1%, +21.9%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +1.8% [-5.3%, +7.9%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -0.0% [-0.1%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -0.7% [-2.2%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -0.9% [-4.8%, +2.9%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4b-0.5.csv
```

## E4c: quantile of late jumps used as cover (A = 0.8), B = 0.5

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4c-0.5.csv
```

## E4c: quantile of late jumps used as cover (A = 0.8), B = 1.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E4c-1.0.csv
```

## E5: overbid on contested drills (A = 0.5), B = 0.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -1.3% [-4.0%, +0.9%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.8% [-1.0%, +3.4%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -1.8% [-3.1%, -0.4%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -0.2% [-1.8%, +1.8%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.1% [-1.5%, +1.2%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -3.2% [-4.0%, -2.2%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +5.6% [+4.4%, +7.2%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +4.9% [+4.3%, +5.5%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +1.6% [+0.5%, +2.7%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +6.4% [+5.1%, +8.2%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +3.9% [+3.0%, +4.8%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +1.9% [+1.1%, +2.7%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -0.0% [-7.1%, +6.0%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +4.5% [-1.1%, +10.6%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -0.9% [-5.0%, +2.8%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +11.2% [-3.0%, +28.6%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +7.2% [+1.7%, +14.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +2.4% [-1.3%, +6.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E5-0.0.csv
```

## E5: overbid on contested drills (A = 0.5), B = 1.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -1.6% [-3.4%, +0.2%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -1.6% [-2.7%, -0.5%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -1.8% [-3.1%, -0.6%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -1.6% [-3.2%, +0.2%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -1.6% [-2.6%, -0.4%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -1.3% [-2.1%, -0.7%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -3.1% [-10.6%, +3.5%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +2.1% [-1.6%, +6.0%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -8.1% [-10.7%, -5.9%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -6.6% [-24.1%, +11.2%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +0.3% [-6.5%, +7.4%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -4.9% [-9.5%, -0.7%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E5-1.0.csv
```

## E6: shelf buffer in ticks of sales (A = 1.0), B = 0.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -1.2% [-4.3%, +1.3%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -2.0% [-3.9%, -0.4%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -0.5% [-1.2%, +0.2%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -0.8% [-1.9%, +0.2%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.3% [-1.8%, +1.1%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -1.3% [-1.9%, -0.8%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -12.9% [-18.1%, -8.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +0.9% [+0.3%, +1.7%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -0.1% [-0.7%, +0.6%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -16.1% [-21.0%, -11.2%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +0.5% [-0.0%, +0.9%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -0.6% [-1.1%, -0.1%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -2.6% [-10.5%, +4.3%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +6.1% [+2.3%, +10.1%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -0.6% [-1.6%, +0.5%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +5.4% [-11.3%, +20.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +9.8% [+2.3%, +16.9%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +4.6% [+1.2%, +7.5%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6-0.0.csv
```

## E6: shelf buffer in ticks of sales (A = 1.0), B = 0.5

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.5% [-0.9%, +2.0%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -2.7% [-5.6%, -0.3%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -0.2% [-1.0%, +0.4%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [-1.2%, +1.6%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.4% [-2.3%, +1.4%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -0.2% [-0.7%, +0.3%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -1.3% [-3.6%, +0.6%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +1.0% [+0.2%, +1.9%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.2% [-0.3%, +0.6%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -2.2% [-5.1%, +0.8%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -0.4% [-1.2%, +0.3%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -0.3% [-0.7%, +0.3%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -3.8% [-11.1%, +2.5%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +2.1% [-0.3%, +4.8%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -0.3% [-2.8%, +2.4%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +6.0% [-12.3%, +28.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +6.3% [-1.5%, +14.2%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +2.8% [+1.0%, +4.9%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6-0.5.csv
```

## E6: shelf buffer in ticks of sales (A = 1.0), B = 2.0

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -2.0% [-5.0%, +0.5%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.0% [-1.5%, +2.4%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -1.1% [-1.7%, -0.6%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -1.3% [-2.2%, -0.6%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -1.0% [-2.5%, +0.5%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -0.9% [-1.5%, -0.3%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -1.0% [-2.5%, +0.4%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -1.7% [-3.3%, -0.5%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -1.7% [-3.1%, -0.4%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +0.4% [-1.9%, +3.2%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -1.7% [-2.9%, -0.6%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -1.7% [-4.0%, -0.1%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -5.3% [-24.0%, +10.2%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -1.0% [-4.0%, +1.8%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -6.7% [-10.7%, -3.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +5.7% [-10.9%, +20.4%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +10.1% [+0.6%, +19.8%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -5.4% [-8.5%, -2.7%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6-2.0.csv
```

## E6b: longest contract signed (A = 12), B = 5

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -10.1% [-12.2%, -8.2%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -11.2% [-13.8%, -8.9%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -9.8% [-10.7%, -9.1%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -8.1% [-10.0%, -6.5%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -29.0% [-37.6%, -20.5%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -16.7% [-19.5%, -14.2%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -40.3% [-48.3%, -32.6%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -19.4% [-22.9%, -16.6%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -35.3% [-53.9%, -17.3%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -20.3% [-30.4%, -10.8%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -39.5% [-60.8%, -18.5%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -11.1% [-24.7%, +0.5%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6b-5.csv
```

## E6b: longest contract signed (A = 12), B = 8

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -2.5% [-4.0%, -1.1%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -4.0% [-6.1%, -2.6%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -2.6% [-4.2%, -0.6%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.8% [-2.2%, +0.5%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -8.7% [-13.1%, -5.0%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -2.9% [-4.1%, -1.8%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -8.5% [-13.7%, -3.7%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -4.1% [-5.9%, -2.6%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -13.0% [-21.7%, -5.5%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -4.3% [-7.3%, -1.4%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -9.7% [-24.4%, +9.8%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +5.0% [-4.8%, +15.2%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6b-8.csv
```

## E6b: longest contract signed (A = 12), B = 20

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -0.7% [-3.6%, +1.9%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +1.6% [+0.7%, +2.4%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.8% [-0.1%, +1.6%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.1% [-1.8%, +1.4%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +3.8% [+2.7%, +5.2%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +2.6% [+1.6%, +3.6%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +4.9% [+3.7%, +6.5%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +2.3% [+1.9%, +2.8%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +1.3% [-6.8%, +8.1%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +7.4% [+4.6%, +10.3%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +22.9% [+12.8%, +34.2%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +9.6% [+2.0%, +17.5%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6b-20.csv
```

## E6b: longest contract signed (A = 12), B = 40

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +0.9% [-2.0%, +3.4%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +1.4% [-1.0%, +3.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +3.1% [+1.8%, +4.8%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: +0.5% [-0.8%, +1.9%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +6.8% [+5.4%, +8.2%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +3.4% [+2.3%, +4.6%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +7.9% [+6.0%, +10.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +3.6% [+2.7%, +4.6%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: +7.4% [-1.0%, +16.7%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +6.7% [+3.5%, +10.5%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +16.1% [-8.6%, +39.3%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +11.2% [+3.4%, +19.4%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +0.0% [+0.0%, +0.0%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E6b-40.csv
```

## E7: reserve for working capital in the auction, ticks (A = 8), B = 3

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -6.5% [-13.1%, +0.1%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -3.1% [-8.3%, +2.0%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: -0.3% [-5.5%, +5.3%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: +0.0% [-0.0%, +0.1%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -0.0% [-0.1%, +0.0%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -0.0% [-0.0%, +0.0%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: +5.2% [+1.0%, +10.1%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: +2.9% [+0.4%, +6.4%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -0.1% [-0.2%, -0.0%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: +1.6% [-0.7%, +4.4%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: +2.4% [-4.0%, +9.9%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -0.1% [-0.1%, -0.0%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -3.4% [-10.5%, +2.8%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: +2.3% [-1.9%, +7.7%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -20.1% [-22.5%, -17.7%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +7.6% [-8.9%, +21.8%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: +1.7% [-6.1%, +9.9%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -14.4% [-16.4%, -12.6%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E7-3.csv
```

## E7: reserve for working capital in the auction, ticks (A = 8), B = 15

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: +4.8% [-6.2%, +16.8%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -2.5% [-12.6%, +7.8%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +3.7% [-4.6%, +15.3%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -2.6% [-6.6%, +0.1%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -2.6% [-7.1%, +0.5%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: -3.6% [-10.2%, +0.1%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -3.6% [-8.3%, +0.4%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -1.0% [-5.6%, +2.9%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -1.0% [-4.8%, +1.6%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -5.1% [-9.1%, -1.5%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -2.6% [-5.1%, -0.3%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: +0.2% [+0.0%, +0.3%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -9.3% [-27.3%, +3.3%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -4.5% [-23.4%, +7.9%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: +2.6% [-16.4%, +12.9%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: +3.7% [-19.3%, +22.6%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -3.1% [-21.8%, +8.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: +8.5% [-12.2%, +21.2%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E7-15.csv
```

## E7: reserve for working capital in the auction, ticks (A = 8), B = 25

```
competition  mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -0.8% [-14.5%, +12.9%] DNQ(B) 0
competition  mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.56  DNQ 0  | B vs A: -3.1% [-13.6%, +8.1%] DNQ(B) 0
competition  mixed  T=50    dpc=1.50  games  12  wins  11  mean rank  1.08  worth/best-rival  1.72  DNQ 0  | B vs A: +9.5% [-3.6%, +26.5%] DNQ(B) 0
competition  smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.06  DNQ 0  | B vs A: -4.4% [-12.2%, +1.7%] DNQ(B) 0
competition  smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  2.05  DNQ 0  | B vs A: -2.0% [-9.9%, +5.1%] DNQ(B) 0
competition  smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  1.74  DNQ 0  | B vs A: +9.4% [-11.7%, +40.6%] DNQ(B) 0
drought      mixed  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 157.94  DNQ 0  | B vs A: -10.4% [-15.3%, -5.2%] DNQ(B) 0
drought      mixed  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 24.13  DNQ 0  | B vs A: -2.1% [-9.9%, +9.1%] DNQ(B) 0
drought      mixed  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival  3.69  DNQ 0  | B vs A: -11.5% [-20.4%, -3.2%] DNQ(B) 0
drought      smart  T=1800  dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 265396.95  DNQ 0  | B vs A: -9.7% [-16.9%, -2.0%] DNQ(B) 0
drought      smart  T=300   dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 22566.82  DNQ 0  | B vs A: -3.0% [-10.5%, +5.1%] DNQ(B) 0
drought      smart  T=50    dpc=1.50  games  12  wins  12  mean rank  1.00  worth/best-rival 542.89  DNQ 0  | B vs A: -3.9% [-13.6%, +6.2%] DNQ(B) 0
famine       mixed  T=1800  dpc=1.50  games  12  wins   5  mean rank  1.83  worth/best-rival  1.23  DNQ 0  | B vs A: -59.1% [-84.3%, -31.1%] DNQ(B) 0
famine       mixed  T=300   dpc=1.50  games  12  wins   4  mean rank  1.83  worth/best-rival  0.82  DNQ 0  | B vs A: -54.8% [-82.9%, -23.1%] DNQ(B) 0
famine       mixed  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.98  DNQ 0  | B vs A: -46.9% [-79.0%, -14.1%] DNQ(B) 0
famine       smart  T=1800  dpc=1.50  games  12  wins   2  mean rank  2.58  worth/best-rival 17.57  DNQ 0  | B vs A: -49.7% [-83.1%, -12.0%] DNQ(B) 0
famine       smart  T=300   dpc=1.50  games  12  wins   1  mean rank  2.42  worth/best-rival  0.68  DNQ 0  | B vs A: -55.2% [-82.3%, -27.0%] DNQ(B) 0
famine       smart  T=50    dpc=1.50  games  12  wins   4  mean rank  2.00  worth/best-rival  0.85  DNQ 0  | B vs A: -44.1% [-78.1%, -8.5%] DNQ(B) 0
rows written to /Users/sorinbirchi/sap_hackathon/results/E7-25.csv
```

