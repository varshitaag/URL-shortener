Functional Requirements--

SHORTEN:given a long messy url, it should give a shortened url.
REDIRECTION:  If clicked, this url should just redirect to the original link.
CUSTOM ALIAS: we should be able to give custom domain names
USER CHOICES: user should be able to delete/disable the urls
COUNT: a count of how many clicks per url should be saved too

Non Functional Requirements--

AVAILABILITY:Very less downtime of system
LATENCY: veyr low
RELIABILITY: it should redircet to the right destination
UNIQUENESS: Every url must be unique
SECURITY: The system should protect againt malicious links.


Mathematically-
New URLs per month| 10 lakh | mid sized public shortener
Read:Write ratio | 100:1 | links are created once, clicked 100 times
Retention | 5 years | Links should rarely die
Peak factor | 3x avg | Traffic at peak is 3x the avg

Traffic--
seconds in a day = 60*60*24= 86400
seconds in a month= 86400 * 30 = 25 lakhs 
-> write QPS= 10 lakh queries / 25 lakhs sec = 0.4 /sec (peak : 0.4*3= 1.2/s)

-> read QPS= 0.4*100 ( 100x of write QPS) = 40/s ( peak : 40*3=120/sec)


Storage--
total URLs in a year= 10 lakh * 12 *5 years= 6 crore

record size(row size)- 
->short code- 7 bytes
->url long- 300 bytes avg
->created_at- 8 bytes
->expires_at - 8 bytes
->user_id - 8 bytes

(avg total- 500 bytes )
+ we should add Postgress row overhead( tuple header, alignement) - gives you 500 bytes/record

Therefore- 6 crores * 500 bytes= 3 TB
(No need to partition or shard the database)

bandwidth--
total_bandwidth= (Read QPS * avg read size) + (Write QPS * avg write size)
= (120 *500 bytes) + (1.2*500 bytes)= 60,600 (0.06 MB/s)
outgoing (redirects): a 302 response will be - headers+location= 500 bytes * 40 requests/sec = 0.02 M B/sec
At peak traffic- 500 bytes * 120 requests/sec = 0.06 MB/sec


cache memory--
80/20 rule, roughly 80% of read requests target about 20% of your datacache size = (reads * avg data size) * cache hit rate
= (40 * 500 bytes) * 0.8
= 20,000 bytes = 0.02 MB (2GB)

##this qunatity is for educational purposes, for me to understand the need of these qunatities.



