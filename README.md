# Ticket booking system
A concert ticket booking app with a React + TypeScript frontend and a Go (golang) backend. 

## How to run the project?
1. Set up the .env for the backend, copy `.env.sample` and update the DB info. It only accepts the postgresql db for now.
2. Copy the `core/db/migrations.sql` file and run it against the DB to be used.
   This is becuase it is just for testing, in real world scenarios, we use migration tools, such as `atlas`.
3. Run the backend, `go run main.go`, it starts the server on the port `9191`.
4. Set up `.env` for the frontend, copy `web/.env.sample` and update necessary info. If ran all as is, no need for updating values.
5. Run `yarn && yarn dev` and open its URL in a browser. But in real world apps. We build the project and use a static site server.

## How is the flow?
When you enter the app, it asks you to choose a user you want to pretend as. The homepage shows the events and their tickets tiers with number of seats available, clicking on a tier takes to its detail page from were you can book seats. Booking only reserves the steats until the payment for it, if not paid within a minute, it will release the seats and no longer can be paid, but another booking can be created with a successful payment. The bookings menu at the top takes to the list of booked steats page.

## How is this project coded?
Paid very much attention to the backend system, didn't have enough time to write extensive tests, but tested manually. However, it is not production ready, just test. It shows the overall concept could be used to create a production grade app, which needs extensive testing, more hardnend validation, etc.

Frontend is largely generated with AI as the main focus is its backend. It could a whole lot more better if I was gonna build it for a production level app. In this case, it is just to provide some UI to the app.

## What's missing or needs improvement (backend focused)?
Well, there a many things and process skipped to wrap this up as fairly as possible. I've mentioned some of the points below.

1. Use a proper logging library, set up sentry etc for monitoring.
2. Use a migration tool such as atlas, becuase in real world scenarios, changes to schema happen while it is being used, also multiple people work on the same project.
3. Strictly follow Normalize, Validate user inputs. (Never trust the user input).
4. Do not expose critical information to the user. This might be happening in this project.
5. Send correct status code when booking, currently it sends 422 on booking errors.
6. Consider using BIGINT instead of INTEGER for the IDs if it is gonna have an exceptionally large ticket inventories.

## Concurrency control and idempotency
Concurrency is handled at the DB level. Ticket reservation uses an atomic SQL update that checks available inventory before increasing the reserved quantity. Booking creation and inventory updates run inside a transaction, so failed operations are rolled back. Have also set up DB constraints such as below to ensure accidental writes won't affect the inventory.

```sql
CONSTRAINT valid_ticket_inventory CHECK (
    total_quantity >= 0
    AND reserved_quantity >= 0
    AND sold_quantity >= 0
    AND reserved_quantity + sold_quantity <= total_quantity
)
```

For idempotency, each booking request has a unique key per user. A DB unique constraint on `(user_id, idempotency_key)` prevents duplicate bookings and returns the existing booking on retries.

Booking confirmation also uses conditional status updates inside a transaction to prevent confirming the same booking multiple times.

We could add `sync.Mutex` at the app level, but it would only work within a single instance. DB-level control works across all instances. This is implemented and tested, but still needs more stress testing.

## Why it might not satisfy 100% of the requirements?
Eventhough it's an small project, making this production-grade takes so much, a few hours or a day would never be enough, it only represents the overall approach.

## How can we scale it to handle 1,000,000 DAU?

The basic principle of scaling is that when a server cannot handle all the traffic, add more servers. However, it's not that straightforward. Let's look at each part.

### Scaling frontend

The frontend is easy to scale since it's a static React application. We can build it, host it on S3 and distribute it using CloudFront CDN. This way, users from different parts of the world can access it from the nearest edge location without hitting our backend.

We can also use proper cache headers to avoid downloading the same assets again and again.

### Scaling backend

**1. Horizontal scaling**

We can run multiple Go backend instances behind a load balancer and scale them based on traffic. For example, we can use ECS with Fargate or EC2 Auto Scaling, but this can be done with other hosting solutions too.

**2. Caching**

Not every user is going to book tickets. Most will just browse events and check availability, so reads will be much more frequent than writes.

We can use Redis to cache event info, ticket tiers, prices and available quantities. Once a booking happens, we can update or flush the related cache using an event driven approach.

The database will always be the source of truth. Cache is only for displaying availability, actual booking must always be checked against the database.

We can also avoid unnecessary DB queries with basic validations. For example, if we know there are only 500 events, an event ID above 500 can be rejected without querying the database.

**3. Database**

I would start with a single PostgreSQL primary database along with read replicas for read-heavy operations.

All booking and payment writes must go to the primary DB to ensure consistency. Event listings and other read operations can use replicas.

We can also use proper indexes and connection pooling. If needed, we can scale the DB vertically or partition large tables later.

**4. Concurrency control**

Adding more backend instances means application-level mutexes alone are not enough. Each instance has its own memory, so they cannot share a mutex.

That's why DB-level concurrency control is important. All booking operations must use transactions and atomic inventory updates to prevent overselling.

I would rather accept a little extra latency on booking than compromise consistency.

**5. High availability**

For 99.99% availability, we can run the application across multiple availability zones, use database replication and automatic failover, along with health checks and regular backups.

We can also deploy backend instances in multiple regions and route users to the nearest one. However, booking writes should still go through a consistent primary DB to avoid overselling.

**Conclusion**

Handling 1,000,000 DAU is not particularly difficult with the right architecture. Not all users will book tickets, and most traffic will likely be reads.

I would start with a CDN, multiple backend instances, Redis and PostgreSQL read replicas. This should give us a good starting point, and we can add more complexity as the actual traffic demands it.