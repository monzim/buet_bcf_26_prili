# Refusal as a Service

### _Task : Build a logistics platform that knows when it cannot work_

## Background

## _FrostByte Logistics_ is a nationwide cold-chain logistics provider, responsible for transporting temperature sensitive goods across multiple cities. Their clients include:

- ## Hospitals receiving vaccines and critical medical supplies.

- ## Retailers selling frozen and perishable foods.

- ## Manufacturers shipping products that must remain refrigerated or frozen.

## Cold-chain logistics is unforgiving. Every shipment has strict temperature requirements. Every route has capacity constraints. Every warehouse has limited cold storage. And every client contract guarantees a minimum delivery — failing them is extremely costly.

## Overconfidence is worse than failure. On a busy day, even a single overlooked constraint can snowball into massive losses. And FrostByte is contract-bound to its clients to deliver with reliability.

## However . . .

## It was a Monday morning. FrostByte was supposed to deliver vaccines to a hospital network, frozen seafood to retailers, and fresh dairy products to distributors.

##

##

## That day \-

- ## A warehouse’s cold storage is nearly full.

- ## A high-priority hospital requires an urgent minimum delivery.

- ## Alternate routes exist but are already near their maximum capacity.

## Everything looked fine on paper, until the deliveries began.

## By afternoon:

- ## The hospital received only 60% of its required vaccines, delaying critical immunizations.

- ## Several frozen goods spoiled mid-route due to overcapacity in refrigeration trucks.

- ## Retailers rejected partial shipments.

## Financial and reputational damage was severe, and client contracts were threatened.

## The day’s disaster revealed a painful truth: planning based on only supply and demand is not enough. FrostByte needed a system to answer a simple but critical question before promising a delivery:

## “Given **today’s** network, can **all** deliveries be fulfilled without violating any route or capacity limits?”

##

##

##

##

## The Challenge

## FrostByte Logistics wants a system that \-

## **refuses impossible plans rather than attempting risky ones**.

## The system will:

- ## Store and manage logistics data (warehouses, routes, products, and commitments).

- ## Expose APIs for daily operations.

- ## Verify if products meet **temperature compatibility** requirements.

- ## **Validate delivery feasibility** before operations begin.

## Ishrak, system architect at FrostByte Logistics, is entrusting your team with this critical task, to make the organization’s service more reliable than before. To help you get started, he has designed a set of required APIs and defined the tasks you need to complete for a working server.

## You can access the required APIs in the following link \-

[Required APIs for FrostByte Route Validation Server](https://github.com/IshrakAdit/bcf26-hackathon-prelims/blob/main/microservice%26devops/APIs.md)

## And the tasks defined are listed below.

Task: Design the Database

Before building a system capable of refusing unsafe delivery plans, we need a reliable representation of our data.

Your first task is to design that foundation.

For this task, you are required to use an SQL database framework, e.g, PostgreSQL, MySQL etc.

Design a minimal, normalized relational database based on the given API requirements and the system goals.

Your design should \-

- Support all the required APIs.
- Avoid redundancy or unnecessary complexity.
- Follow good relational design principles (normalization, clear relationships, appropriate constraints).

For this task, you must submit \-

- An **md** file with Schema Documentation
  - Clearly describe all database tables.
  - Include fields, data types, primary keys, foreign keys, and relationships.
- An **sql** file as a Database Setup Script
  - sql queries required **only** to create the database schema.
  - Include table definitions, constraints, indexes (if any), and relationships.
  - No need to include any seed or sample data.
  - As mentioned above, use an SQL db framework.

Task: Design Microservice Architecture

As the system evolves to handle real world complexities, Ishrak figures that clear separation of responsibilities and long term scalability will be significant for this challenge. So he leaves a note for you to plan ahead for a more reliable server architecture.

Hence, your next task is to design logical microservices based on the system goals, the required APIs, and the database schema you have designed.

Your design should \-

- Identify logical service boundaries
- Reflect how the system can scale and remain maintainable.

For this task, you must submit \-

- An **md** file with Microservice Documentation
  - List the microservices
  - Clearly describe their responsibilities
  - Map the required APIs to corresponding microservices
  - Map the database schemas to corresponding microservices

However, due to time constraints for now \-

    You **are not required to implement this** for the preliminary round.

This is a design-only task and implementation of your design will be a problem for another day.

**Remember, implementing microservice architecture will be mandatory in the final round.**

Task: Develop the Server

Now comes a critical stage, the core engine of our reliable service.

You need to develop a fully working server that implements the required APIs, with a solid logical flow underneath, capable of handling system requests to validate delivery plans before they are executed.

Keep the following key points in mind while building your core component \-

Docker Containerization:  
You will be required to run your server and database fully with docker. This is mandatory to evaluate your server functionality.  
Upon running the server, your database will contain empty tables only.  
We will populate the tables with API calls and then test how the critical APIs function. ( More on this later )

API Coverage: Design a server that will serve all required APIs.

Choice of Framework: You are free to choose a framework of your own (spring, node js, django etc).

PORT Requirement :  
 For functional testing,  
**You must run the server on port 8000 in localhost**  
After running the server, available working APIs should be like this \-

- POST localhost:8000/locations
- GET localhost:8000/locations

and so on.  
All of the expected API endpoints are given with the API requirements for your convenience.  
TEST Requirements: For simplicity of functional testing of your server \-

- Do not use any unnecessary secrets in your code
- Do not use any env files or any other secret configuration files  
  We will run your server with only one docker command to test the APIs (more on this later)
- Do not implement an authentication or authorization flow.

      After running the server, all APIs must respond without any authentication.

Understand the Functional Evaluation:  
Once again, your system architect has taken it upon himself to make things easy for you, and has designed a list of example APIs to help you understand how your database will be populated and how your server functionality will be evaluated through API calls.  
You can find the list of example APIs [here](https://github.com/IshrakAdit/bcf26-hackathon-prelims/blob/main/microservice%26devops/seed-apis.md).

Choice of Architecture:  
You can choose one of the following architectures to build the server \-

- Monolithic
- Microservice

This choice is open for the preliminary round due to time constraints.

Architecture choice will not affect your marks.  
Again, remember, in the final round, implementing microservice architecture will be mandatory.

For this task, you must submit \-

- Full server codebase implementing all required APIs.

Limit usage of AI/LLM generated contents.  
AI detection scores exceeding a certain threshold may be penalized.

AI/LLM usage might be overlooked for repetitive or common code components.

Task: Containerize Your Works

Not quite there yet.  
FrostByte’s operations lead, Irtiaz insists that the new system needs to be portable and consistent across all environments, for validating delivery plans across multiple network points.

Your next task is to make it easily operational for any device within the FrostByte network.

You are required to \-

- Dockerize the server
  - Write a minimal dockerfile to containerize your server
- Unify server and database under one single file \-
  - Write a single docker compose file to start your server and database.

IMPORTANT: Execution Guidelines  
We will test functionality of your submission by running only two commands:

- git clone https-link-to-your-repository.git
- docker compose up \--build \-d

If that does not work, we will evaluate your submission only based on your submitted codes and designs.  
IMPORTANT: Dockerized Database Requirements

- The database must **initialize automatically** with your designed schema when the containers start.
- It will only contain empty tables upon running
- There will be no seed or sample data
- We will populate the database through API calls for testing

{ Hint: This can be achieved by setting one or more SQL files to run at the database container’s entrypoint }

For this task, you must submit \-

- Dockerfile for your server
- Docker compose file
- SQL file for initial database setup

Task: Automated Safety Nets

Yes, we have learned the hard way that even small mistakes can snowball into full-blown disasters. To avoid another “Monday Mayhem”, reliable tests are set as the final requirements before the server is trusted.

For our minimal viable product, Irtiaz recognizes the critical APIs that must not escape testing before deployment.

Your final task is to write unit tests for the following APIs \-

- POST /locations
- POST /network/validate

Your tests should cover all cases described in the API requirements for these endpoints, including success and failure scenarios.

To make these tests automated and continuous, you are also required to write a github action file, that will \-

- Trigger whenever a commit is pushed to the remote repository
- Runs all unit tests for the critical APIs.
- Passes only if all tests succeed.
- Fails immediately if any single test fails.

For this task, you must submit \-

- Unit tests for the critical APIs
- The gitHub actions workflow file (.yaml)

Call out to the Participants

FrostByte is not expecting you to make a full submission of all tasks completed.

We are aware that the given tasks may be challenging to complete within the given time constraints comfortably.

Hence, your submission will be evaluated not only based on the completeness of all your tasks, but also on the depth of your work.

**Each task is eligible for abundant partial marks.**

Focus on understanding the given challenges and prepare submissions that will distinguish your work in each task.

**Any submission, complete or incomplete, will be evaluated fairly for eligibility to advance to the final round.**

Final Submission

FrostByte is expecting a clean submission of your efforts for evaluation. Here is a final note as a submission guideline \-

- Create a new github repository.
- **The repository must be created after the problem has been released.**
- **You are not allowed to push any commits to this repository after the deadline. Exceptions will be heavily penalized.**

- Add the following github accounts to your repository as collaborators with editor access for evaluation \-
  - IshrakAdit
  - irtiaz
  - dezade

- Setup your project folder in the following manner to submit your works.

  root project folder

      |--- .github

      |	|--- actions

      |		|--- automate\_tests.yaml

  |--- database

  | |--- init.sql (sql file to initiate database with docker compose)

  |--- docs

  | |--- architecture

  | |--- microservices.md

  | |--- database

  | |--- schemas.md

  | |--- schemas.sql

  |--- server

  | |--- (backend codebase)  
   | |--- tests

  | |--- (unit tests)

  | |--- Dockerfile

  |--- docker-compose.yaml

Give it your best. Final’s at stake. Best of Luck.
