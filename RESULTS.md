# pglimits results

Generated from `results/*.json`.

## fts

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| elasticsearch | workers=4 | 142232 | 4741 | 0.81 | 0.94 | 1.59 | 4.03 | 77.9 | 0 |  |
| elasticsearch | workers=16 | 396333 | 13211 | 1.17 | 1.59 | 2.06 | 5.41 | 14.2 | 0 |  |
| elasticsearch | workers=32 | 455757 | 15192 | 2.08 | 2.64 | 3.39 | 7.29 | 19.9 | 0 |  |
| postgres | rate_qps=0 workers=4 | 236467 | 7882 | 0.43 | 0.64 | 1.63 | 8.53 | 42.2 | 0 |  |
| postgres | rate_qps=0 workers=16 | 592058 | 19735 | 0.72 | 1.24 | 2.12 | 3.31 | 9.5 | 0 |  |
| postgres | rate_qps=0 workers=32 | 687110 | 22904 | 1.18 | 2.38 | 4.64 | 8.13 | 18.2 | 0 |  |

## mixed_fts

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 1.15 | 1.99 | 3.23 | 4.96 | 23.4 | 0 | phase=solo |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 0.83 | 1.76 | 3.03 | 4.65 | 6.3 | 0 | phase=under_queue_churn |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 1.19 | 1.80 | 2.90 | 5.13 | 22.5 | 0 | phase=solo |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 0.80 | 1.88 | 3.56 | 5.37 | 7.8 | 0 | phase=under_queue_churn |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 0.84 | 1.49 | 4.42 | 27.27 | 77.4 | 0 | phase=solo |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 0.85 | 2.06 | 328.25 | 586.83 | 796.1 | 0 | phase=under_queue_churn |

## mixed_fts_bgqueue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2551980 | 42533 | 10816.92 | 19273.46 | 21374.18 | 21718.70 | 21755.9 | 0 | phase=background_churn_during_fts produced=4.07246e+06 backlog_at_end=1.52056e+06 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2455600 | 40927 | 12083.79 | 20249.14 | 22194.90 | 22518.63 | 22555.4 | 0 | phase=background_churn_during_fts produced=4.01378e+06 backlog_at_end=1.55826e+06 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 1048880 | 17481 | 5249.26 | 8305.95 | 8867.09 | 9001.59 | 9029.2 | 0 | phase=background_churn_during_fts produced=1.24796e+06 backlog_at_end=199160 |

## mixed_pubsub

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 449640 | 9992 | 0.45 | 0.56 | 2.13 | 3.09 | 4.2 | 0 | phase=solo published=44964 expected_deliveries=449640 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 449920 | 9998 | 0.54 | 1.55 | 3.25 | 5.02 | 12.6 | 0 | phase=under_queue_churn published=44992 expected_deliveries=449920 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 449640 | 9992 | 0.46 | 0.57 | 2.04 | 3.03 | 5.9 | 0 | phase=solo published=44964 expected_deliveries=449640 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 449750 | 9994 | 0.55 | 1.60 | 3.43 | 5.41 | 9.7 | 0 | phase=under_queue_churn published=44975 expected_deliveries=449750 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 449620 | 9992 | 0.45 | 0.56 | 1.00 | 2.02 | 11.6 | 0 | phase=solo published=44962 expected_deliveries=449620 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 449870 | 9997 | 0.50 | 0.89 | 1.80 | 2.99 | 10.7 | 0 | phase=under_queue_churn published=44987 expected_deliveries=449870 |

## mixed_pubsub_bgqueue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2340920 | 39015 | 12954.67 | 22906.23 | 24304.60 | 24418.34 | 24429.9 | 0 | phase=background_churn_during_pubsub produced=3.9726e+06 backlog_at_end=1.63176e+06 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2117360 | 35289 | 15591.59 | 23680.17 | 27055.68 | 27079.11 | 27081.8 | 0 | phase=background_churn_during_pubsub produced=3.83238e+06 backlog_at_end=1.7151e+06 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 1074320 | 17905 | 7272.50 | 11295.18 | 13189.31 | 13315.98 | 13339.6 | 0 | phase=background_churn_during_pubsub produced=1.35368e+06 backlog_at_end=279440 |

## mixed_vector

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 1.91 | 2.33 | 3.02 | 3.63 | 5.3 | 0 | phase=solo recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 1.96 | 3.01 | 4.64 | 6.38 | 11.0 | 0 | phase=under_queue_churn recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 1.90 | 2.36 | 3.09 | 3.80 | 7.1 | 0 | phase=solo recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 1.98 | 3.20 | 4.97 | 6.84 | 9.1 | 0 | phase=under_queue_churn recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 1.76 | 2.09 | 2.86 | 4.85 | 13.9 | 0 | phase=solo recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 1.88 | 3.03 | 4.63 | 6.97 | 14.1 | 0 | phase=under_queue_churn recall_at_10=0.893 |

## mixed_vector_bgqueue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2403740 | 40062 | 12039.41 | 21004.05 | 22394.87 | 22679.81 | 22708.5 | 0 | phase=background_churn_during_vector produced=3.95032e+06 backlog_at_end=1.54666e+06 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2306260 | 38438 | 13580.00 | 22076.13 | 23407.35 | 23472.04 | 23490.4 | 0 | phase=background_churn_during_vector produced=3.90324e+06 backlog_at_end=1.59706e+06 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2086180 | 34770 | 12310.03 | 18506.31 | 20452.74 | 20574.86 | 20592.9 | 0 | phase=background_churn_during_vector produced=3.2812e+06 backlog_at_end=1.19512e+06 |

## pubsub

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | payload_bytes=64 publish_rate_msgs_sec=500 publishers=16 subscribers=10 | 99960 | 4998 | 0.92 | 1.25 | 2.29 | 3.00 | 5.3 | 0 | published=9996 expected_deliveries=99960 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=2000 publishers=16 subscribers=10 | 399990 | 20000 | 0.35 | 0.42 | 0.48 | 0.78 | 3.0 | 0 | published=39999 expected_deliveries=399990 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=5000 publishers=16 subscribers=10 | 999805 | 49990 | 0.55 | 0.70 | 0.87 | 2.23 | 8.6 | 0 | published=99981 expected_deliveries=999810 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=10000 publishers=16 subscribers=10 | 1968539 | 98427 | 0.74 | 1.02 | 1.45 | 2.49 | 5.4 | 0 | published=196852 expected_deliveries=1.96852e+06 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=20000 publishers=16 subscribers=10 | 2344157 | 117208 | 1.37 | 1.69 | 2.02 | 2.77 | 11.0 | 0 | published=234417 expected_deliveries=2.34417e+06 |
| redis | payload_bytes=64 publish_rate_msgs_sec=500 publishers=16 subscribers=10 | 99930 | 4996 | 0.92 | 1.35 | 2.18 | 3.40 | 6.5 | 0 | published=9994 expected_deliveries=99940 |
| redis | payload_bytes=64 publish_rate_msgs_sec=2000 publishers=16 subscribers=10 | 399989 | 19999 | 0.32 | 0.37 | 0.44 | 0.59 | 5.4 | 0 | published=39999 expected_deliveries=399990 |
| redis | payload_bytes=64 publish_rate_msgs_sec=5000 publishers=16 subscribers=10 | 999951 | 49998 | 0.50 | 0.61 | 0.77 | 1.54 | 6.7 | 0 | published=99998 expected_deliveries=999980 |
| redis | payload_bytes=64 publish_rate_msgs_sec=10000 publishers=16 subscribers=10 | 1989750 | 99488 | 0.68 | 0.99 | 1.46 | 2.22 | 11.3 | 0 | published=198982 expected_deliveries=1.98982e+06 |
| redis | payload_bytes=64 publish_rate_msgs_sec=20000 publishers=16 subscribers=10 | 2845906 | 142295 | 1.16 | 1.44 | 1.69 | 2.03 | 16.0 | 0 | published=284609 expected_deliveries=2.84609e+06 |

## queue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 2026860 | 45041 | 8231.46 | 15787.17 | 16199.16 | 16305.47 | 16317.5 | 0 | produced=3.17344e+06 backlog_at_end=1.14666e+06 |
| postgres | consumer_batch=20 consumers=16 mode=twophase payload_bytes=200 producer_batch=20 producers=8 rate_jobs_sec=0 | 2129680 | 47326 | 9795.93 | 17900.11 | 19867.28 | 20132.06 | 20156.8 | 0 | produced=3.82978e+06 backlog_at_end=1.70026e+06 |
| postgres | consumer_batch=20 consumers=16 mode=delete payload_bytes=200 producer_batch=20 producers=8 rate_jobs_sec=0 | 3258660 | 72415 | 1134.23 | 2651.57 | 3612.34 | 3695.45 | 3703.9 | 0 | produced=3.47392e+06 backlog_at_end=215100 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.00 | 1.95 | 2.50 | 11.88 | 15.7 | 0 | produced=224980 backlog_at_end=0 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 0.98 | 1.94 | 2.44 | 10.37 | 12.2 | 0 | produced=224980 backlog_at_end=0 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.00 | 2.01 | 2.46 | 11.01 | 14.7 | 0 | produced=224980 backlog_at_end=0 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 368312 | 8185 | 21316.64 | 38392.63 | 42244.79 | 42629.09 | 42671.8 | 0 | produced=7.10776e+06 backlog_at_end=6.739448e+06 |
| redis | consumers=16 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=8 rate_jobs_sec=0 | 498787 | 11084 | 21379.17 | 38454.78 | 42276.87 | 42656.48 | 42698.7 | 0 | produced=9.73374e+06 backlog_at_end=9.234953e+06 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224988 | 5000 | 1.30 | 2.18 | 2.35 | 2.50 | 3.7 | 0 | produced=225000 backlog_at_end=12 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.29 | 2.18 | 2.35 | 2.54 | 4.9 | 0 | produced=224980 backlog_at_end=0 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224988 | 5000 | 1.29 | 2.18 | 2.34 | 2.50 | 4.5 | 0 | produced=225000 backlog_at_end=12 |

## vector

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | ef_search=40 rate_qps=0 workers=16 | 193311 | 6444 | 2.41 | 3.75 | 5.23 | 6.60 | 40.5 | 0 | recall_at_10=0.819 |
| postgres | ef_search=64 rate_qps=0 workers=16 | 152182 | 5073 | 3.13 | 4.64 | 6.50 | 8.17 | 17.3 | 0 | recall_at_10=0.893 |
| postgres | ef_search=128 rate_qps=0 workers=16 | 106887 | 3563 | 4.32 | 6.76 | 9.32 | 11.60 | 17.1 | 0 | recall_at_10=0.949 |
| qdrant | hnsw_ef=40 workers=16 | 141274 | 4709 | 3.22 | 4.78 | 7.97 | 11.19 | 18.7 | 0 | recall_at_10=0.968 |
| qdrant | hnsw_ef=64 workers=16 | 128406 | 4280 | 3.61 | 4.84 | 7.52 | 10.76 | 14.8 | 0 | recall_at_10=0.987 |
| qdrant | hnsw_ef=128 workers=16 | 115799 | 3860 | 4.04 | 5.20 | 7.91 | 11.59 | 23.5 | 0 | recall_at_10=0.994 |
