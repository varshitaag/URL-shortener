TOOL----WHAT PROBLEM IT SOLVES----WHAT HAPPENS IF IT DIES

Postgres----losing a link----shortened url not found--

Redis----Redirects must be fast under peak load----redirect latency increases, 

Kafka----Counting clicks must not slow down redirects----There is no decoupling between producer and consumer

Nginx----Distributes traffic across different instances if many http req come at once---- no load balancing

url shortner ---- gives the shortened url code(my main code logic)----no shortened url generated at all

ARCHITECTURE(HIGH LEVEL)-

-> FLOW 1: [REDIRECTION]

User sends req to url-shortener
   |
Nginx(receives the http req and distributed it among different backend instances)
   |
Backend instances (ex: port 8001,8002,8003)
Backend looks up at Redis (if not found) then Postgres
   |
Backend redirect the original browser

-> FLOW 2: [CLICK_ANALYTICS]

User sends req to url-shortener
   |
Nginx(receives the http req and distributed it among different backend instances)
   |
Backend instances (ex: port 8001,8002,8003)
Backend looks up at Redis (if not found) then Postgres
   |
Backend publishes a click event to Kafka (topic: url-clicks)
   |
An analytics Wroker consumes the event from kafka
   |
The worker processes the event (updates click counts, notes the country, device etc) and stores it in "analytics database"
   |
Backend returns 302 to redirect the original url




