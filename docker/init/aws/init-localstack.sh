#!/bin/bash

set -e
awslocal sqs create-queue --queue-name ecommerce-events
awslocal s3 mb s3://ecommerce-uploads