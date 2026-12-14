<a href="https://www.mailerlite.com"><img src="https://app.mailerlite.com/assets/images/logo-color.png" width="200px"/></a>

MailerLite Golang SDK

[![MIT licensed](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE) [![Go Reference](https://pkg.go.dev/badge/github.com/mailerlite/mailerlite-go.svg)](https://pkg.go.dev/github.com/mailerlite/mailerlite-go)

# Table of Contents

- [Installation](#installation)
- [Usage](#usage)
    - [Subscribers](#subscribers)
        - [Get a list of subscribers](#get-a-list-of-subscribers)
        - [Get a single subscriber](#get-a-single-subscriber)
        - [Count all subscribers](#count-all-subscribers)
        - [Create a subscriber](#createupsert-a-subscriber)
        - [Update a subscriber](#update-a-subscriber)
        - [Delete a subscriber](#delete-a-subscriber)
        - [Fetch subscriber activity](#fetch-subscriber-activity)
        - [Get single import](#get-single-import)
    - [Groups](#groups)
        - [Get a list of groups](#get-a-list-of-groups)
        - [Create a group](#create-a-group)
        - [Update a group](#update-a-group)
        - [Delete a group](#delete-a-group)
        - [Get subscribers belonging to a group](#get-subscribers-belonging-to-a-group)
        - [Assign subscriber to a group](#assign-subscriber-to-a-group)
        - [Unassign subscriber from a group](#unassign-subscriber-from-a-group)
        - [Import subscribers to a group](#import-subscribers-to-a-group)
    - [Segments](#segments)
        - [Get a list of segments](#get-a-list-of-segments)
        - [Update a segment](#update-a-segment)
        - [Update a segment name and filter](#update-a-segment-name-and-filter)
        - [Delete a segment](#delete-a-segment)
        - [Get subscribers belonging to a segment](#get-subscribers-belonging-to-a-segment)
    - [Fields](#fields)
        - [Get a list of fields](#get-a-list-of-fields)
        - [Create a field](#create-a-field)
        - [Update a field](#update-a-field)
        - [Delete a field](#delete-a-field)
    - [Automations](#automations)
        - [Get a list of automations](#get-a-list-of-automations)
        - [Get an automation](#get-an-automation)
        - [Get subscribers activity for an automation](#get-subscribers-activity-for-an-automation)
        - [Create a draft automation](#create-a-draft-automation)
        - [Delete an automation](#delete-an-automation)
        - [Update an automation](#update-an-automation)
        - [Copy an automation](#copy-an-automation)
        - [Enable an automation](#enable-an-automation)
        - [Disable an automation](#disable-an-automation)
        - [Send a test of an automation](#send-a-test-of-an-automation)
        - [Add subscribers to an automation](#add-subscribers-to-an-automation)
        - [Re-add subscribers to an automation](#re-add-subscribers-to-an-automation)
        - [Copy automation activity subscribers to a group](#copy-automation-activity-subscribers-to-a-group)
        - [Cancel active automation runs](#cancel-active-automation-runs)
        - [Skip the delay of active automation runs](#skip-the-delay-of-active-automation-runs)
        - [Get a list of automation triggers](#get-a-list-of-automation-triggers)
        - [Create an automation trigger](#create-an-automation-trigger)
        - [Get an automation trigger](#get-an-automation-trigger)
        - [Update an automation trigger](#update-an-automation-trigger)
        - [Delete an automation trigger](#delete-an-automation-trigger)
        - [Get a list of automation steps](#get-a-list-of-automation-steps)
        - [Create an automation step](#create-an-automation-step)
        - [Get an automation step](#get-an-automation-step)
        - [Update an automation step](#update-an-automation-step)
        - [Delete an automation step](#delete-an-automation-step)
        - [Copy an automation step](#copy-an-automation-step)
        - [Reorder automation steps](#reorder-automation-steps)
        - [Select an automation A/B test winner](#select-an-automation-ab-test-winner)
        - [Get an automation email content](#get-an-automation-email-content)
        - [Update an automation email content](#update-an-automation-email-content)
        - [Get an automation email report stats](#get-an-automation-email-report-stats)
        - [Get an automation email e-commerce stats](#get-an-automation-email-e-commerce-stats)
        - [Get an automation email unsubscribe reasons](#get-an-automation-email-unsubscribe-reasons)
        - [Get a list of automation templates](#get-a-list-of-automation-templates)
        - [Create an automation from a template](#create-an-automation-from-a-template)
        - [Get automation step run counts](#get-automation-step-run-counts)
        - [Get an automation step run count](#get-an-automation-step-run-count)
        - [Get automation trigger run counts](#get-automation-trigger-run-counts)
        - [Get an automation trigger run count](#get-an-automation-trigger-run-count)
        - [Get automation A/B test stats](#get-automation-ab-test-stats)
        - [Get an automation A/B test step stats](#get-an-automation-ab-test-step-stats)
        - [Get subscribers of an automation step](#get-subscribers-of-an-automation-step)
        - [Get subscribers of an automation trigger](#get-subscribers-of-an-automation-trigger)
        - [Get automation order activity](#get-automation-order-activity)
        - [Get automation email totals](#get-automation-email-totals)
        - [Get automation e-commerce totals](#get-automation-e-commerce-totals)
    - [Campaigns](#campaigns)
        - [Get a list of campaigns](#get-a-list-of-campaigns)
        - [Get a campaign](#get-a-campaign)
        - [Create a campaign](#create-a-campaign)
        - [Update a campaign](#update-a-campaign)
        - [Schedule a campaign](#schedule-a-campaign)
        - [Cancel a ready campaign](#cancel-a-ready-campaign)
        - [Start a deliverability check](#start-a-deliverability-check)
        - [Get a deliverability check](#get-a-deliverability-check)
        - [Delete a campaign](#delete-a-campaign)
        - [Get subscribers activity for a campaign](#get-subscribers-activity-for-a-campaign)
    - [Forms](#forms)
        - [Get a list of forms](#get-a-list-of-forms)
        - [Get a form](#get-a-form)
        - [Update a form](#update-a-form)
        - [Delete a form](#delete-a-form)
        - [Get subscribers of a form](#get-subscribers-of-a-form)
    - [Batching](#batching)
        - [Create a new batch](#create-a-new-batch)
    - [Webhooks](#webhooks)
        - [Get a list of webhooks](#get-a-list-of-webhooks)
        - [Get a webhook](#get-a-webhook)
        - [Create a webhook](#update-a-webhook)
        - [Update a webhook](#update-a-webhook)
        - [Delete a webhook](#delete-a-webhook)
    - [Timezones](#timezones)
        - [Get a list of timezones](#get-a-list-of-timezones)
    - [Campaign languages](#campaign-languages)
        - [Get a list of languages](#get-a-list-of-languages)
    - [Emails](#emails)
        - [Create a campaign with the simple editor](#create-a-campaign-with-the-simple-editor)
        - [Get an email](#get-an-email)
        - [Get the HTML of an email](#get-the-html-of-an-email)
        - [Get a block of an email](#get-a-block-of-an-email)
        - [Insert a block into an email](#insert-a-block-into-an-email)
        - [Update the content of a block](#update-the-content-of-a-block)
        - [Move a block](#move-a-block)
        - [Delete a block](#delete-a-block)
        - [Validate a block](#validate-a-block)
        - [Update the design settings of an email](#update-the-design-settings-of-an-email)
        - [Validate the design settings of an email](#validate-the-design-settings-of-an-email)
        - [Save an email as a template](#save-an-email-as-a-template)
        - [Get a list of versions of an email](#get-a-list-of-versions-of-an-email)
        - [Save a version of an email](#save-a-version-of-an-email)
        - [Restore a version of an email](#restore-a-version-of-an-email)
        - [Retry a write with an idempotency key](#retry-a-write-with-an-idempotency-key)
    - [Brand styles](#brand-styles)
        - [Get the brand styles](#get-the-brand-styles)
    - [Files](#files)
        - [Get a list of files](#get-a-list-of-files)
    - [E-commerce shops](#e-commerce-shops)
        - [Get a list of shops](#get-a-list-of-shops)
        - [Get a shop](#get-a-shop)
        - [Create a shop](#create-a-shop)
        - [Update a shop](#update-a-shop)
        - [Delete a shop](#delete-a-shop)
    - [E-commerce products](#e-commerce-products)
        - [Get a list of products](#get-a-list-of-products)
        - [Get a product](#get-a-product)
        - [Create a product](#create-a-product)
        - [Update a product](#update-a-product)
        - [Delete a product](#delete-a-product)
        - [Enable or disable a product](#enable-or-disable-a-product)
        - [Assign categories to a product](#assign-categories-to-a-product)
    - [E-commerce product variants](#e-commerce-product-variants)
        - [Get a list of product variants](#get-a-list-of-product-variants)
        - [Sync product variants](#sync-product-variants)
        - [Update a product variant](#update-a-product-variant)
        - [Delete a product variant](#delete-a-product-variant)
    - [E-commerce categories](#e-commerce-categories)
        - [Get a list of categories](#get-a-list-of-categories)
        - [Get a category](#get-a-category)
        - [Create a category](#create-a-category)
        - [Update a category](#update-a-category)
        - [Delete a category](#delete-a-category)
        - [Get products belonging to a category](#get-products-belonging-to-a-category)
        - [Assign a product to a category](#assign-a-product-to-a-category)
        - [Unassign a product from a category](#unassign-a-product-from-a-category)
    - [E-commerce customers](#e-commerce-customers)
        - [Get a list of customers](#get-a-list-of-customers)
        - [Get a customer](#get-a-customer)
        - [Create a customer](#create-a-customer)
        - [Update a customer](#update-a-customer)
        - [Delete a customer](#delete-a-customer)
    - [E-commerce orders](#e-commerce-orders)
        - [Get a list of orders](#get-a-list-of-orders)
        - [Get an order](#get-an-order)
        - [Create an order](#create-an-order)
        - [Update an order](#update-an-order)
        - [Delete an order](#delete-an-order)
    - [E-commerce carts](#e-commerce-carts)
        - [Get a list of carts](#get-a-list-of-carts)
        - [Get a cart](#get-a-cart)
        - [Update a cart](#update-a-cart)
    - [E-commerce cart items](#e-commerce-cart-items)
        - [Get a list of cart items](#get-a-list-of-cart-items)
        - [Get a cart item](#get-a-cart-item)
        - [Create a cart item](#create-a-cart-item)
        - [Update a cart item](#update-a-cart-item)
        - [Delete a cart item](#delete-a-cart-item)
    - [E-commerce imports](#e-commerce-imports)
        - [Import products](#import-products)
        - [Import categories](#import-categories)
        - [Import customers](#import-customers)
        - [Import orders](#import-orders)
    - [E-commerce reports and settings](#e-commerce-reports-and-settings)
        - [Get the revenue stats of a shop](#get-the-revenue-stats-of-a-shop)
        - [Get the revenue stats of a campaign](#get-the-revenue-stats-of-a-campaign)
        - [Get the orders of a campaign](#get-the-orders-of-a-campaign)
        - [Get the revenue stats of a subscriber](#get-the-revenue-stats-of-a-subscriber)
        - [Get the orders of a subscriber](#get-the-orders-of-a-subscriber)
        - [Get the e-commerce settings](#get-the-e-commerce-settings)

# Installation
We recommend using this package with golang [modules](https://github.com/golang/go/wiki/Modules)

```
$ go get github.com/mailerlite/mailerlite-go
```

# Usage

## Subscribers

### Get a list of subscribers

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListSubscriberOptions{
		Limit: 200,
		Page:  0,
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: "active",
		}},
	}

	subscribers, _, err := client.Subscriber.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(subscribers.Meta.Total)
}
```

### Get a single subscriber

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	getOptions := &mailerlite.GetSubscriberOptions{
		SubscriberID: "subscriber-id",
		//Email: "client@example.com"
	}

	subscriber, _, err := client.Subscriber.Get(ctx, getOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(subscriber.Data.Email)
}
```

### Count all subscribers

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	count, _, err := client.Subscriber.Count(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(count.Total)
}
```

### Create/Upsert a subscriber

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	subscriber := &mailerlite.UpsertSubscriber{
		Email: "example@example.com",
		Fields: map[string]interface{}{
			"city": "Vilnius",
		},
	}

	newSubscriber, _, err := client.Subscriber.Upsert(ctx, subscriber)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newSubscriber.Data.Email)
}
```

### Update a subscriber

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	subscriber := &mailerlite.UpdateSubscriber{
		ID:    "1",
		Email: "example@example.com",
		Fields: map[string]interface{}{
			"company": "MailerLite",
		},
	}

	newSubscriber, _, err := client.Subscriber.Update(ctx, subscriber)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newSubscriber.Data.Email)
}
```

### Delete a subscriber

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Subscriber.Delete(ctx, "subscriber-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Subscriber Deleted")
}
```

### Fetch subscriber activity

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListActivityOptions{
		SubscriberID: "subscriber-id",
		Filters: &[]mailerlite.Filter{{
			Name:  "log_name",
			Value: "email_open",
		}},
		Page:  1,
		Limit: 25,
	}

	_, _, err := client.Subscriber.ActivityLog(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get single import

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	importReport, _, err := client.Subscriber.GetImport(ctx, "import-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(importReport.Data.Done)
}
```

## Groups

### Get a list of groups

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListGroupOptions{
		Page:  1,
		Limit: 10,
		Sort:  mailerlite.SortByName,
	}

	groups, _, err := client.Group.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(groups.Meta.Total)
}
```

### Create a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Group.Create(ctx, "group-name")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Group.Update(ctx, "group-id", "Group Name")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Group.Delete(ctx, "69861610909337422")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers belonging to a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listSubscriberOptions := &mailerlite.ListGroupSubscriberOptions{
		GroupID: "group-id",
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: "active",
		}},
	}

	subscribers, _, err := client.Group.Subscribers(ctx, listSubscriberOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(subscribers.Meta.Total)
}
```

### Assign subscriber to a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Group.Assign(ctx, "group-id", "subscriber-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Unassign subscriber from a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Group.UnAssign(ctx, "group-id", "subscriber-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Import subscribers to a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.ImportSubscribersOptions{
		Subscribers: []mailerlite.ImportSubscriber{
			{
				Email: "example@example.com",
				Fields: map[string]interface{}{
					"name": "Example",
				},
			},
			{
				Email: "another@example.com",
			},
		},
	}

	_, _, err := client.Group.ImportSubscribers(ctx, "group-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Segments

### Get a list of segments

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListSegmentOptions{
		Page:  1,
		Limit: 10,
	}

	_, _, err := client.Segment.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update a segment

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Segment.Update(ctx, "segment-id", "Segment Name")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update a segment name and filter

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.UpdateSegmentOptions{
		Name: "Segment Name",
	}

	_, _, err := client.Segment.UpdateWithOptions(ctx, "segment-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete a segment

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Segment.Delete(ctx, "segment-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers belonging to a segment

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listSubscriberOptions := &mailerlite.ListSegmentSubscriberOptions{
		SegmentID: "segment-id",
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: "active",
		}},
	}

	_, _, err := client.Segment.Subscribers(ctx, listSubscriberOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Fields

### Get a list of fields

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListFieldOptions{
		Page:  1,
		Limit: 10,
		Filters: &[]mailerlite.Filter{{
			Name:  "keyword",
			Value: "name",
		}},
		Sort: mailerlite.SortByName,
	}

	_, _, err := client.Field.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create a field

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	// text, number or data
	_, _, err := client.Field.Create(ctx, "field-name", "field-type")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update a field

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Field.Update(ctx, "field-id", "Field name")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete a field

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Field.Delete(ctx, "field-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

## Automations

### Get a list of automations

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListAutomationOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: true,
		}},
		Page:  1,
		Limit: 10,
	}

	_, _, err := client.Automation.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.Get(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers activity for an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListAutomationSubscriberOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: "active",
		}},
		AutomationID: "automation-id",
		Page:         1,
		Limit:        10,
	}

	_, _, err := client.Automation.Subscribers(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create a draft automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.Create(ctx, "Automation Name")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Automation.Delete(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.UpdateAutomationOptions{
		Name: "Automation Name",
	}

	_, _, err := client.Automation.Update(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Copy an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.Copy(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Enable an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.Enable(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Disable an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.Disable(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Send a test of an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.TestAutomationOptions{
		Email: "test@example.com",
	}

	_, err := client.Automation.Test(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Add subscribers to an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AddSubscribersToAutomationOptions{
		Emails: []string{"test@example.com"},
	}

	_, err := client.Automation.AddSubscribers(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Re-add subscribers to an automation

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.ReaddAutomationSubscribersOptions{
		ReaddSubscribersTo: "last_failed_step",
		Filter: mailerlite.AutomationActivityFilter{
			Status: "failed",
		},
	}

	_, err := client.Automation.Readd(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Copy automation activity subscribers to a group

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationActivityAddToGroupOptions{
		DestinationGroups: []string{"group-id"},
		Filter: mailerlite.AutomationActivityFilter{
			Status: "completed",
		},
	}

	_, err := client.Automation.ActivityAddToGroup(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Cancel active automation runs

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationActivityOptions{
		Filter: mailerlite.AutomationActivityFilter{
			Status: "active",
		},
	}

	_, err := client.Automation.ActivityCancelAutomation(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Skip the delay of active automation runs

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationActivityOptions{
		Filter: mailerlite.AutomationActivityFilter{
			Status: "active",
		},
	}

	_, err := client.Automation.ActivitySkipDelay(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get a list of automation triggers

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.ListTriggers(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create an automation trigger

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.CreateAutomationTriggerOptions{
		Type: mailerlite.AutomationTriggerTypeSubscriberJoinsGroup,
		Data: map[string]interface{}{
			"group_ids": []string{"group-id"},
		},
	}

	_, _, err := client.Automation.CreateTrigger(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation trigger

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.GetTrigger(ctx, "automation-id", "trigger-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update an automation trigger

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.UpdateAutomationTriggerOptions{
		Data: map[string]interface{}{
			"group_ids": []string{"group-id"},
		},
	}

	_, _, err := client.Automation.UpdateTrigger(ctx, "automation-id", "trigger-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete an automation trigger

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Automation.DeleteTrigger(ctx, "automation-id", "trigger-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get a list of automation steps

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.ListSteps(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create an automation step

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.CreateAutomationStepOptions{
		Type:     mailerlite.AutomationStepTypeDelay,
		ParentID: "parent-step-id",
		Data: map[string]interface{}{
			"unit":  "days",
			"value": 1,
		},
	}

	_, _, err := client.Automation.CreateStep(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation step

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.GetStep(ctx, "automation-id", "step-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update an automation step

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.UpdateAutomationStepOptions{
		Data: map[string]interface{}{
			"unit":  "days",
			"value": 2,
		},
	}

	_, _, err := client.Automation.UpdateStep(ctx, "automation-id", "step-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete an automation step

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.DeleteAutomationStepOptions{
		BranchToDelete: mailerlite.AutomationBranchAll,
	}

	_, err := client.Automation.DeleteStep(ctx, "automation-id", "step-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Copy an automation step

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.CopyAutomationStepOptions{
		ParentID: "parent-step-id",
	}

	_, _, err := client.Automation.CopyStep(ctx, "automation-id", "step-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Reorder automation steps

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.ReorderAutomationStepsOptions{
		DraggedStepID:   "step-id",
		NewParentStepID: "parent-step-id",
	}

	_, _, err := client.Automation.ReorderSteps(ctx, "automation-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Select an automation A/B test winner

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.SelectAbTestWinnerOptions{
		AbTestWinner: mailerlite.AutomationBranchAPath,
	}

	_, _, err := client.Automation.SelectAbTestWinner(ctx, "automation-id", "step-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation email content

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.GetEmailContent(ctx, "automation-id", "email-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update an automation email content

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.UpdateAutomationEmailContentOptions{
		HTML: "<p>Hello</p>",
	}

	_, _, err := client.Automation.UpdateEmailContent(ctx, "automation-id", "email-id", options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation email report stats

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationEmailStatsOptions{
		AutomationID: "automation-id",
		EmailID:      "email-id",
		StartDate:    "2026-01-01",
		EndDate:      "2026-01-31",
	}

	_, _, err := client.Automation.EmailReportStats(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation email e-commerce stats

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationEmailStatsOptions{
		AutomationID: "automation-id",
		EmailID:      "email-id",
	}

	_, _, err := client.Automation.EmailEcommerceOverviewStats(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation email unsubscribe reasons

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.EmailUnsubscribeReasons(ctx, "automation-id", "email-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get a list of automation templates

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListAutomationTemplateOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "type",
			Value: "welcome",
		}},
		Page:  1,
		Limit: 10,
	}

	_, _, err := client.Automation.ListTemplates(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create an automation from a template

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.SelectTemplate(ctx, "template-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get automation step run counts

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.StepRunCounts(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation step run count

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.StepRunCount(ctx, "automation-id", "step-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get automation trigger run counts

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.TriggerRunCounts(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation trigger run count

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.TriggerRunCount(ctx, "automation-id", "trigger-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get automation A/B test stats

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.AbStepsStats(ctx, "automation-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get an automation A/B test step stats

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Automation.AbStepStats(ctx, "automation-id", "step-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers of an automation step

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListAutomationStepSubscriberOptions{
		AutomationID: "automation-id",
		StepID:       "step-id",
		Status:       "queued",
		Page:         1,
		Limit:        10,
	}

	_, _, err := client.Automation.StepSubscribers(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers of an automation trigger

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListAutomationTriggerSubscriberOptions{
		AutomationID: "automation-id",
		TriggerID:    "trigger-id",
		Status:       "completed",
		Page:         1,
		Limit:        10,
	}

	_, _, err := client.Automation.TriggerSubscribers(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get automation order activity

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListAutomationOrderActivityOptions{
		AutomationID: "automation-id",
		TimeFrame:    "month",
		Page:         1,
		Limit:        10,
	}

	_, _, err := client.Automation.OrderActivity(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get automation email totals

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationStatsOptions{
		AutomationID: "automation-id",
	}

	_, _, err := client.Automation.MonthlyEmailTotals(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get automation e-commerce totals

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.AutomationStatsOptions{
		AutomationID: "automation-id",
	}

	_, _, err := client.Automation.MonthlyEcommerceTotals(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Campaigns

### Get a list of campaigns

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListCampaignOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: "draft",
		}},
		Page:  1,
		Limit: 10,
	}

	_, _, err := client.Campaign.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Campaign.Get(ctx, "campaign-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	emails := &[]mailerlite.Emails{
		{
			Subject:  "Subject",
			FromName: "Your Name",
			From:     "your@domain.com",
			Content:  "<p>This is the HTML content</p>",
		},
	}

	campaign := &mailerlite.CreateCampaign{
		Name:   "Campaign Name",
		Type:   mailerlite.CampaignTypeRegular,
		Emails: *emails,
	}

	_, _, err := client.Campaign.Create(ctx, campaign)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	emails := &[]mailerlite.Emails{
		{
			Subject:  "Subject",
			FromName: "Your Name",
			From:     "your@domain.com",
			Content:  "<p>This is the HTML content</p>",
		},
	}

	campaign := &mailerlite.UpdateCampaign{
		Name:   "Campaign Name",
		Type:   mailerlite.CampaignTypeRegular,
		Emails: *emails,
	}

	_, _, err := client.Campaign.Update(ctx, "campaign-id", campaign)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Schedule a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	schedule := &mailerlite.ScheduleCampaign{
		Delivery: mailerlite.CampaignScheduleTypeInstant,
	}

	_, _, err := client.Campaign.Schedule(ctx, "campaign-id", schedule)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Cancel a ready campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Campaign.Cancel(ctx, "campaign-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Start a deliverability check

Checks a draft campaign's content and inbox placement before you send it. Content checks finish in seconds, but inbox placement takes a few minutes, so poll the check until `Placement.Status` is `complete` or `failed`. Starting a check while one is running, or before the email has changed, returns the existing check. You can start 10 checks per hour per account.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	check, _, err := client.Campaign.StartDeliverabilityCheck(ctx, "campaign-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(check.Data.ID)
}
```

### Get a deliverability check

`Score` is nil until the check is complete. `IsOutdated` turns true once the email changes, so start a new check after editing it. Each finding sets the fields that belong to its `Type`, such as `Phrase` and `Location` for `spam_phrase`, or `URL` and `Status` for `broken_link`.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	check, _, err := client.Campaign.GetDeliverabilityCheck(ctx, "campaign-id", "check-id")
	if err != nil {
		log.Fatal(err)
	}

	for _, result := range check.Data.Checks {
		for _, finding := range result.Findings {
			log.Printf("%s: %s", result.Type, finding.Type)
		}
	}
}
```

### Delete a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Campaign.Delete(ctx, "campaign-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers activity for a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListCampaignSubscriberOptions{
		CampaignID: "campaign-id",
		Filters: &[]mailerlite.Filter{
			{
				Name:  "type",
				Value: "opened",
			},
			{
				Name:  "search",
				Value: "subscriber@example.com",
			},
		},
		Page:  1,
		Limit: 10,
	}

	_, _, err := client.Campaign.Subscribers(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Forms

### Get a list of forms

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListFormOptions{
		Type:  mailerlite.FormTypePopup,
		Page:  1,
		Limit: 10,
		Filters: &[]mailerlite.Filter{{
			Name:  "name",
			Value: "Form Name",
		}},
		Sort: mailerlite.SortByName,
	}

	_, _, err := client.Form.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get a form

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	form, _, err := client.Form.Get(ctx, "form-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(form.Data.Name)
}
```

### Update a form

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Form.Update(ctx, "form-id", "Form Name")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete a form

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Form.Delete(ctx, "form-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get subscribers of a form

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListFormSubscriberOptions{
		Page:  1,
		Limit: 10,
		Filters: &[]mailerlite.Filter{{
			Name:  "status",
			Value: "active",
		}},
	}

	_, _, err := client.Form.Subscribers(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Batching

### Create a new batch

TBC

## Webhooks

### Get a list of webhooks

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.ListWebhookOptions{
		Sort:  mailerlite.SortByName,
		Page:  1,
		Limit: 10,
	}

	_, _, err := client.Webhook.List(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Get a webhook

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Webhook.Get(ctx, "webhook-id")
	if err != nil {
		log.Fatal(err)
	}
}
```

### Create a webhook

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.CreateWebhookOptions{
		Name:   "",
		Events: []string{"subscriber.bounced"},
		Url:    "https://example.com/webhook",
	}

	_, _, err := client.Webhook.Create(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Update a webhook

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	options := &mailerlite.UpdateWebhookOptions{
		WebhookID: "webhook-id",
		Events:    []string{"subscriber.bounced", "subscriber.unsubscribed"},
		Name:      "Update",
	}

	_, _, err := client.Webhook.Update(ctx, options)
	if err != nil {
		log.Fatal(err)
	}
}
```

### Delete a webhook

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Webhook.Delete(ctx, "75000728688526795")
	if err != nil {
		log.Fatal(err)
	}
}
```

## Timezones

### Get a list of timezones

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Timezone.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Campaign languages

### Get a list of languages

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, _, err := client.Campaign.Languages(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Emails

These endpoints work on emails built with the simple editor. Get the email ID from a campaign's `emails` array.

To get a simple editor email, create a campaign with `Editor: mailerlite.EmailEditorSimple`. You can set `Editor` only when you create the campaign. Do not set `Content`. If the email does not use the simple editor, the API returns a `422` error.

`TemplateID` is optional, and works only with `Editor: mailerlite.EmailEditorSimple`. Use a simple editor template from the shared gallery, or a template that you saved from your own email with `client.Email.CreateTemplate`. The API copies the template into the new email. Without `TemplateID`, the email starts from the default blank template. Use the same `Editor` and the same `TemplateID` on every email of the campaign.

Every write must send the `etag` that the last read or write of the email returned. If the etag is empty, the API returns a `422` error. If the email changed after that read or write, the API returns a `409` error with the code `mailerlite.ErrorCodeVersionConflict`. The `Etag` field of the `*mailerlite.ErrorResponse` contains the current etag of the email.

If an email, block or version ID is empty, the SDK returns `mailerlite.ErrEmptyID` and sends no request. If an ID contains a character that is not a digit, the SDK returns `mailerlite.ErrInvalidID` and sends no request.

The SDK does not check the other values, for example the placement. It sends them as you give them. The API checks them and returns an error. The validate methods return `Valid: false` with the errors.

### Create a campaign with the simple editor

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	campaign := &mailerlite.CreateCampaign{
		Name: "Campaign Name",
		Type: mailerlite.CampaignTypeRegular,
		Emails: []mailerlite.Emails{
			{
				Subject:  "Subject",
				FromName: "Your Name",
				From:     "your@domain.com",
				Editor:   mailerlite.EmailEditorSimple,
			},
		},
	}

	root, _, err := client.Campaign.Create(ctx, campaign)
	if err != nil {
		log.Fatal(err)
	}

	email, _, err := client.Email.Get(ctx, root.Data.Emails[0].ID)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(email.Etag)
}
```

### Get an email

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	email, _, err := client.Email.Get(ctx, "email-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(email.Etag)
}
```

### Get the HTML of an email

The HTML is a preview. Do not send it yourself, because it contains personalization tokens and no tracking URLs.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	html, _, err := client.Email.GetHTML(ctx, "email-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(html.Data.HTML)
}
```

### Get a block of an email

`Placement` gives the IDs of the blocks before and after the block.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	block, _, err := client.Email.GetBlock(ctx, "email-id", "block-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(block.Data.Type)
}
```

### Insert a block into an email

Without `Placement`, the block goes at the end of the email. `EditorContent` is required. Use an empty map for a block with no content, such as a divider.

If the API removes attributes or `mobile` keys that the block type does not declare, the response has `Rejected` with the keys of the removed values. The API saves the rest of the block.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	email, _, err := client.Email.Get(ctx, "email-id")
	if err != nil {
		log.Fatal(err)
	}

	block := &mailerlite.CreateEmailBlockOptions{
		Type: mailerlite.EmailBlockTypeParagraph,
		EditorContent: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{"type": "text", "text": "Hello"},
			},
		},
		Placement: &mailerlite.EmailBlockPosition{
			Position: mailerlite.EmailBlockPositionAfter,
			BlockID:  "block-id",
		},
		Etag: email.Etag,
	}

	created, _, err := client.Email.CreateBlock(ctx, "email-id", block)
	if err != nil {
		log.Fatal(err)
	}

	// Use created.Etag for the next write to this email.
	log.Print(created.Data.ID)
}
```

### Update the content of a block

`EditorContent` replaces the whole content of the block. Get the block first, change it, and send all of it back.

If the API removes attributes or `mobile` keys that the block type does not declare, the response has `Rejected` with the keys of the removed values.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	block, _, err := client.Email.GetBlock(ctx, "email-id", "block-id")
	if err != nil {
		log.Fatal(err)
	}

	content := block.Data.EditorContent
	content["attrs"] = map[string]interface{}{"textAlign": "center"}

	updated, _, err := client.Email.UpdateBlock(ctx, "email-id", "block-id", &mailerlite.UpdateEmailBlockOptions{
		EditorContent: content,
		Etag:          block.Etag,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updated.Etag)
}
```

### Move a block

The position is `start`, `end`, `before` or `after`. `BlockID` is required for `before` and `after`, and must be a sibling of the block.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	moved, _, err := client.Email.MoveBlock(ctx, "email-id", "block-id", &mailerlite.MoveEmailBlockOptions{
		Placement: mailerlite.EmailBlockPosition{
			Position: mailerlite.EmailBlockPositionBefore,
			BlockID:  "other-block-id",
		},
		Etag: "etag-from-the-last-read-or-write",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Print(moved.Etag)
}
```

### Delete a block

The blocks nested in the block are deleted too. The response has only the new etag of the email.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	deleted, _, err := client.Email.DeleteBlock(ctx, "email-id", "block-id", "etag-from-the-last-read-or-write")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(deleted.Etag)
}
```

### Validate a block

This checks a block against the same rules as an insert, and saves nothing. Invalid content is a successful request, so check `Valid` and `Errors`.

If the content is valid but an insert would remove some keys, the result has `Rejected` with these keys.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	result, _, err := client.Email.ValidateBlock(ctx, &mailerlite.CreateEmailBlockOptions{
		Type: mailerlite.EmailBlockTypeParagraph,
		EditorContent: map[string]interface{}{
			"attrs": map[string]interface{}{"textAlign": "center"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	if !result.Valid {
		log.Print(result.Errors)
	}
}
```

### Update the design settings of an email

Set only the keys to change. The API stores every value that you send on the email, also a value that is the same as the account value.

- To unset a brand colour, send an empty string. The API stores the value empty, and the email then uses the account value.
- To unset a footer text, send an empty editor document: an empty `EditorContent` map, or a map with an empty `content` list.
- Other colours, sizes, `Button.BorderRadius` and `Brand.Style` cannot be empty. An empty string gives a `422` error.

If the API removes an unsafe value, the response has `Rejected` with the keys of the removed values.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	updated, _, err := client.Email.UpdateSettings(ctx, "email-id", &mailerlite.UpdateEmailSettingsOptions{
		EmailSettings: mailerlite.EmailSettings{
			Brand: &mailerlite.EmailBrandSettings{
				Mode:            mailerlite.String(mailerlite.EmailBrandModeCustom),
				BackgroundColor: mailerlite.String("#f4f4f4"),
			},
		},
		Etag: "etag-from-the-last-read-or-write",
	})
	if err != nil {
		log.Fatal(err)
	}

	if updated.Rejected != nil {
		log.Print(updated.Rejected.Keys)
	}
}
```

### Validate the design settings of an email

This checks a settings change against the same rules as an update, and saves nothing. No etag is necessary.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	result, _, err := client.Email.ValidateSettings(ctx, "email-id", &mailerlite.UpdateEmailSettingsOptions{
		EmailSettings: mailerlite.EmailSettings{
			Button: &mailerlite.EmailButtonSettings{BorderRadius: mailerlite.String("12")},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	if !result.Valid {
		log.Print(result.Errors)
	}
}
```

### Save an email as a template

To start a new campaign from the saved template, convert `template.Data.ID` to an `int` with `strconv.Atoi`, and send it as `TemplateID` when you create the campaign.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	template, _, err := client.Email.CreateTemplate(ctx, "email-id", &mailerlite.CreateEmailTemplateOptions{
		Name: "Newsletter",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Print(template.Data.ID)
}
```

### Get a list of versions of an email

The list is newest first. `Current` marks the version that the email is on now.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	versions, _, err := client.Email.ListVersions(ctx, "email-id", &mailerlite.ListEmailVersionOptions{
		Page:  1,
		Limit: 10,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Print(len(versions.Data))
}
```

### Save a version of an email

Changes made through the API do not save a version. If nothing changed since the last version, the API returns that version with status `200` instead of `201`.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	version, _, err := client.Email.CreateVersion(ctx, "email-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(version.Data.ID)
}
```

### Restore a version of an email

The API saves the replaced state as a version first, so you can undo a restore. The response is the restored email.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	email, _, err := client.Email.RestoreVersion(ctx, "email-id", "version-id", "etag-from-the-last-read-or-write")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(email.Etag)
}
```

### Retry a write with an idempotency key

If a write fails with a network error, you do not know if the API did the write. Send the write with an idempotency key, and retry it with the same key and the same request. If the first request succeeded, the API returns the stored response again and does not do the write two times.

- Use a new key for each write. The API keeps a key for 24 hours.
- If the key is empty, the SDK sends no `Idempotency-Key` header.
- The SDK does not check the format of the key. The API returns a `400` error for an invalid key.
- `net/http` returns an error for a key with a control character, for example a new line. It then sends no request.
- For HTTP/1.1, `net/http` removes spaces at the start and the end of the key.
- The same key with a different request returns a `422` error. If the first request is still running, the API returns a `409` error without a code.
- The API uses the key only for the POST, PATCH and DELETE requests of `client.Email`, except the validate methods.

```go
package main

import (
	"context"
	"errors"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	block := &mailerlite.CreateEmailBlockOptions{
		Type:          mailerlite.EmailBlockTypeDivider,
		EditorContent: map[string]interface{}{},
		Etag:          "etag-from-the-last-read-or-write",
	}

	keyCtx := mailerlite.WithIdempotencyKey(ctx, "insert-divider-0001")

	created, res, err := client.Email.CreateBlock(keyCtx, "email-id", block)
	var errResp *mailerlite.ErrorResponse
	if err != nil && !errors.As(err, &errResp) {
		// Network error: retry with the same key and the same request.
		created, res, err = client.Email.CreateBlock(keyCtx, "email-id", block)
	}
	if err != nil {
		log.Fatal(err)
	}

	log.Print(created.Data.ID, res.IsIdempotentReplay())
}
```

## Brand styles

### Get the brand styles

The response has the account palette (`Brand`, `nil` if the account has none), the default palette and the presets. To apply a preset to an email, send its `Identifier` as `Brand.Style` in `Email.UpdateSettings`.

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	styles, _, err := client.BrandStyle.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}

	for _, preset := range styles.Data.Presets {
		log.Print(preset.Identifier)
	}
}
```

## Files

### Get a list of files

Use a file URL to put an image into an email block. You can filter by `name` (partial match) and `type` (`image`, `pdf` or `epub`).

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListFileOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "type",
			Value: mailerlite.FileTypeImage,
		}},
		Sort:  mailerlite.SortByCreatedAtDescending,
		Page:  1,
		Limit: 10,
	}

	files, _, err := client.File.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files.Data {
		log.Print(file.URL)
	}
}
```

## E-commerce shops

### Get a list of shops

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Page:  1,
		Limit: 25,
	}

	shops, _, err := client.Ecommerce.Shop.List(ctx, listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, shop := range shops.Data {
		log.Print(shop.Name)
	}
}
```

### Get a shop

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	shop, _, err := client.Ecommerce.Shop.Get(ctx, "shop-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(shop.Data.Name)
}
```

### Create a shop

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	shop := &mailerlite.ShopParams{
		Name:     "My shop",
		Url:      "https://shop.example.com",
		Currency: "EUR",
	}

	newShop, _, err := client.Ecommerce.Shop.Create(ctx, shop)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newShop.Data.ID)
}
```

### Update a shop

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	shop := &mailerlite.ShopParams{
		Name:    "New name",
		Enabled: mailerlite.Bool(true),
	}

	updatedShop, _, err := client.Ecommerce.Shop.Update(ctx, "shop-id", shop)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedShop.Data.Name)
}
```

### Delete a shop

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Shop.Delete(ctx, "shop-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Shop Deleted")
}
```

## E-commerce products

### Get a list of products

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListProductOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "enabled",
			Value: true,
		}},
		Sort:  "-created_at",
		Limit: 25,
	}

	products, _, err := client.Ecommerce.Product.List(ctx, "shop-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, product := range products.Data {
		log.Print(product.Name)
	}
}
```

### Get a product

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	product, _, err := client.Ecommerce.Product.Get(ctx, "shop-id", "product-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(product.Data.Name)
}
```

### Create a product

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	price := 19.99

	product := &mailerlite.ProductParams{
		Name:       "Red T-shirt",
		ResourceID: "red-t-shirt",
		Price:      &price,
		Url:        "https://shop.example.com/red-t-shirt",
	}

	newProduct, _, err := client.Ecommerce.Product.Create(ctx, "shop-id", product)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newProduct.Data.ID)
}
```

### Update a product

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	product := &mailerlite.ProductParams{
		Name: "Blue T-shirt",
	}

	updatedProduct, _, err := client.Ecommerce.Product.Update(ctx, "shop-id", "product-id", product)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedProduct.Data.Name)
}
```

### Delete a product

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Product.Delete(ctx, "shop-id", "product-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Product Deleted")
}
```

### Enable or disable a product

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	product, _, err := client.Ecommerce.Product.ChangeStatus(ctx, "shop-id", "product-id", false)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(product.Data.Enabled)
}
```

### Assign categories to a product

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	// Set replace to true to remove the categories that are not in the list.
	product, _, err := client.Ecommerce.Product.AssignCategories(ctx, "shop-id", "product-id", []string{"category-id"}, true)
	if err != nil {
		log.Fatal(err)
	}

	for _, category := range product.Data.Categories {
		log.Print(category.Name)
	}
}
```

## E-commerce product variants

### Get a list of product variants

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	variants, _, err := client.Ecommerce.ProductVariant.List(ctx, "shop-id", "product-id")
	if err != nil {
		log.Fatal(err)
	}

	for _, variant := range variants.Data {
		log.Print(variant.Name)
	}
}
```

### Sync product variants

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	variants := []mailerlite.ProductVariantParams{
		{
			Name:       "Large",
			Attributes: map[string]string{"size": "L"},
			ResourceID: "variant-l",
		},
	}

	product, _, err := client.Ecommerce.ProductVariant.Sync(ctx, "shop-id", "product-id", variants)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(len(product.Data.Variants))
}
```

### Update a product variant

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	variant := &mailerlite.ProductVariantParams{
		Name:       "Extra large",
		Attributes: map[string]string{"size": "XL"},
	}

	product, _, err := client.Ecommerce.ProductVariant.Update(ctx, "shop-id", "product-id", "variant-id", variant)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(product.Data.Name)
}
```

### Delete a product variant

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.ProductVariant.Delete(ctx, "shop-id", "product-id", "variant-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Product Variant Deleted")
}
```

## E-commerce categories

### Get a list of categories

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Limit: 25,
	}

	categories, _, err := client.Ecommerce.Category.List(ctx, "shop-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, category := range categories.Data {
		log.Print(category.Name)
	}
}
```

### Get a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	category, _, err := client.Ecommerce.Category.Get(ctx, "shop-id", "category-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(category.Data.Name)
}
```

### Create a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	category := &mailerlite.CategoryParams{
		Name: "Hats",
	}

	newCategory, _, err := client.Ecommerce.Category.Create(ctx, "shop-id", category)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newCategory.Data.ID)
}
```

### Update a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	category := &mailerlite.CategoryParams{
		Name: "Caps",
	}

	updatedCategory, _, err := client.Ecommerce.Category.Update(ctx, "shop-id", "category-id", category)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedCategory.Data.Name)
}
```

### Delete a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Category.Delete(ctx, "shop-id", "category-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Category Deleted")
}
```

### Get products belonging to a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Limit: 25,
	}

	products, _, err := client.Ecommerce.Category.Products(ctx, "shop-id", "category-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, product := range products.Data {
		log.Print(product.Name)
	}
}
```

### Assign a product to a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Category.AssignProduct(ctx, "shop-id", "category-id", "product-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Product Assigned")
}
```

### Unassign a product from a category

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Category.UnassignProduct(ctx, "shop-id", "category-id", "product-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Product Unassigned")
}
```

## E-commerce customers

### Get a list of customers

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "email",
			Value: "customer@example.com",
		}},
	}

	customers, _, err := client.Ecommerce.Customer.List(ctx, "shop-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, customer := range customers.Data {
		log.Print(customer.Email)
	}
}
```

### Get a customer

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	customer, _, err := client.Ecommerce.Customer.Get(ctx, "shop-id", "customer-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(customer.Data.Email)
}
```

### Create a customer

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	customer := &mailerlite.CustomerParams{
		Email:            "customer@example.com",
		AcceptsMarketing: mailerlite.Bool(true),
	}

	newCustomer, _, err := client.Ecommerce.Customer.Create(ctx, "shop-id", customer)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newCustomer.Data.ID)
}
```

### Update a customer

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	customer := &mailerlite.CustomerParams{
		Name: "Jane",
	}

	updatedCustomer, _, err := client.Ecommerce.Customer.Update(ctx, "shop-id", "customer-id", customer)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedCustomer.Data.Email)
}
```

### Delete a customer

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Customer.Delete(ctx, "shop-id", "customer-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Customer Deleted")
}
```

## E-commerce orders

### Get a list of orders

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Filters: &[]mailerlite.Filter{{
			Name:  "attributed",
			Value: true,
		}},
	}

	orders, _, err := client.Ecommerce.Order.List(ctx, "shop-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, order := range orders.Data {
		log.Print(order.ID, order.Total)
	}
}
```

### Get an order

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	order, _, err := client.Ecommerce.Order.Get(ctx, "shop-id", "order-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(order.Data.Status)
}
```

### Create an order

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	order := &mailerlite.CreateOrderParams{
		Customer: mailerlite.CustomerParams{
			Email: "customer@example.com",
		},
		Cart: mailerlite.OrderCartParams{
			Items: []mailerlite.CartItemParams{{
				EcommerceProductID: "product-id",
				Quantity:           1,
			}},
		},
		Status: "complete",
	}

	newOrder, _, err := client.Ecommerce.Order.Create(ctx, "shop-id", order)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newOrder.Data.ID)
}
```

### Update an order

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	order := &mailerlite.UpdateOrderParams{
		Status: "complete",
	}

	updatedOrder, _, err := client.Ecommerce.Order.Update(ctx, "shop-id", "order-id", order)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedOrder.Data.Status)
}
```

### Delete an order

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.Order.Delete(ctx, "shop-id", "order-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Order Deleted")
}
```

## E-commerce carts

### Get a list of carts

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Limit: 25,
	}

	carts, _, err := client.Ecommerce.Cart.List(ctx, "shop-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, cart := range carts.Data {
		log.Print(cart.ID, cart.CartTotal)
	}
}
```

### Get a cart

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	cart, _, err := client.Ecommerce.Cart.Get(ctx, "shop-id", "cart-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(cart.Data.CheckoutUrl)
}
```

### Update a cart

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	cart := &mailerlite.UpdateCartParams{
		CheckoutUrl: "https://shop.example.com/cart",
	}

	updatedCart, _, err := client.Ecommerce.Cart.Update(ctx, "shop-id", "cart-id", cart)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedCart.Data.CheckoutUrl)
}
```

## E-commerce cart items

### Get a list of cart items

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	listOptions := &mailerlite.ListEcommerceOptions{
		Limit: 25,
	}

	items, _, err := client.Ecommerce.CartItem.List(ctx, "shop-id", "cart-id", listOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range items.Data {
		log.Print(item.Product.Name, item.Quantity)
	}
}
```

### Get a cart item

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	item, _, err := client.Ecommerce.CartItem.Get(ctx, "shop-id", "cart-id", "item-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print(item.Data.Quantity)
}
```

### Create a cart item

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	item := &mailerlite.CartItemParams{
		EcommerceProductID: "product-id",
		Quantity:           1,
	}

	newItem, _, err := client.Ecommerce.CartItem.Create(ctx, "shop-id", "cart-id", item)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(newItem.Data.ID)
}
```

### Update a cart item

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	item := &mailerlite.CartItemParams{
		Quantity: 2,
	}

	updatedItem, _, err := client.Ecommerce.CartItem.Update(ctx, "shop-id", "cart-id", "item-id", item)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(updatedItem.Data.Quantity)
}
```

### Delete a cart item

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	_, err := client.Ecommerce.CartItem.Delete(ctx, "shop-id", "cart-id", "item-id")
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Cart Item Deleted")
}
```

## E-commerce imports

### Import products

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	products := []mailerlite.ProductParams{
		{Name: "Red T-shirt", ResourceID: "red-t-shirt"},
		{Name: "Blue T-shirt", ResourceID: "blue-t-shirt"},
	}

	_, err := client.Ecommerce.Import.Products(ctx, "shop-id", products)
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Products Imported")
}
```

### Import categories

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	categories := []mailerlite.CategoryParams{
		{Name: "Hats", ResourceID: "hats"},
	}

	_, err := client.Ecommerce.Import.Categories(ctx, "shop-id", categories)
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Categories Imported")
}
```

### Import customers

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	customers := []mailerlite.CustomerParams{
		{Email: "customer@example.com"},
	}

	_, err := client.Ecommerce.Import.Customers(ctx, "shop-id", customers)
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Customers Imported")
}
```

### Import orders

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	orders := []mailerlite.CreateOrderParams{{
		Customer: mailerlite.CustomerParams{
			Email: "customer@example.com",
		},
		Cart: mailerlite.OrderCartParams{
			Items: []mailerlite.CartItemParams{{
				EcommerceProductID: "product-id",
				Quantity:           1,
			}},
		},
	}}

	_, err := client.Ecommerce.Import.Orders(ctx, "shop-id", orders)
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Orders Imported")
}
```

## E-commerce reports and settings

### Get the revenue stats of a shop

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	statsOptions := &mailerlite.ShopStatsOptions{
		StartDate: "2026-10-01",
		EndDate:   "2026-10-31",
	}

	stats, _, err := client.Ecommerce.Shop.Stats(ctx, "shop-id", statsOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(stats.Data.Ecommerce.Revenue)
}
```

### Get the revenue stats of a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	reportOptions := &mailerlite.EcommerceReportOptions{
		ShopID: "shop-id",
	}

	stats, _, err := client.Campaign.EcommerceStats(ctx, "campaign-id", reportOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(stats.Data.Ecommerce.Revenue)
}
```

### Get the orders of a campaign

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	reportOptions := &mailerlite.EcommerceReportOptions{
		ShopID: "shop-id",
		Limit:  25,
	}

	orders, _, err := client.Campaign.EcommerceOrders(ctx, "campaign-id", reportOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, order := range orders.Data {
		log.Print(order.Subscriber.Email, order.Total)
	}
}
```

### Get the revenue stats of a subscriber

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	reportOptions := &mailerlite.EcommerceReportOptions{
		ShopID: "shop-id",
	}

	stats, _, err := client.Subscriber.EcommerceStats(ctx, "subscriber-id", reportOptions)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(stats.Data.Ecommerce.OrdersCount)
}
```

### Get the orders of a subscriber

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	reportOptions := &mailerlite.EcommerceReportOptions{
		ShopID: "shop-id",
		Limit:  25,
	}

	orders, _, err := client.Subscriber.EcommerceOrders(ctx, "subscriber-id", reportOptions)
	if err != nil {
		log.Fatal(err)
	}

	for _, order := range orders.Data {
		log.Print(order.Order, order.Total)
	}
}
```

### Get the e-commerce settings

```go
package main

import (
	"context"
	"log"

	"github.com/mailerlite/mailerlite-go"
)

var APIToken = "Api Token Here"

func main() {
	client := mailerlite.NewClient(APIToken)

	ctx := context.TODO()

	settings, _, err := client.Ecommerce.Setting.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(settings.Data.AttributionWindow)
}
```

# Testing

We provide interfaces for all services to help with testing. Save this as `subscribers_test.go` and run `go test`:

```go
package main

import (
	"context"
	"testing"

	"github.com/mailerlite/mailerlite-go"
)

type mockSubscriberService struct {
	mailerlite.SubscriberService
}

func (m *mockSubscriberService) List(ctx context.Context, options *mailerlite.ListSubscriberOptions) (*mailerlite.RootSubscribers, *mailerlite.Response, error) {
	return &mailerlite.RootSubscribers{Data: []mailerlite.Subscriber{{Email: "example@example.com"}}}, nil, nil
}

func TestListSubscribers(t *testing.T) {
	client := &mailerlite.Client{}
	client.Subscriber = &mockSubscriberService{}

	ctx := context.Background()
	result, _, err := client.Subscriber.List(ctx, nil)
	if err != nil || len(result.Data) == 0 || result.Data[0].Email != "example@example.com" {
		t.Fatalf("mock failed")
	}
}
```

[pkg/testing](https://golang.org/pkg/testing/)

```
$ go test
```

<a name="support-and-feedback"></a>

# Support and Feedback

In case you find any bugs, submit an issue directly here in GitHub.

You are welcome to create SDK for any other programming language.

If you have any trouble using our API or SDK feel free to contact our support by
email [info@mailerlite.com](mailto:info@mailerlite.com)

The official API documentation is at [https://developers.mailerlite.com](https://developers.mailerlite.com)

<a name="license"></a>

# License

[The MIT License (MIT)](LICENSE)
