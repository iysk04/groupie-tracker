# Groupie Tracker

## Description

Groupie Tracker is a web application built with Go, HTML, and CSS. You can browse artists and bands, view their members, and explore their concert schedules.

The Go server fetches data from the [Groupie Trackers API](https://groupietrackers.01edu.ai/api), decodes the JSON responses, and uses HTML templates to display the results. It uses only the Go standard library.

## Features

- Shows each artist's photo, the year they started, and the release date of their first album.
- Lists band members on each artist's page.
- Pairs each concert location with its dates in a table.
- Lets you expand the full lists of concert locations and dates.
- Supports keyboard navigation and adjusts the layout for desktop and mobile screens.

## Usage

You need Go 1.25 or later and an internet connection.

Start the server from the project folder.

```bash
go run .
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

Select an artist to open their page. For example, choose [Queen](http://localhost:8080/artist?id=1) and select **Concerts** to jump to the schedule. Choose **Back to artist list** to return to Queen's card.

## Author

Ismaeel Thani — [GitHub](https://github.com/iysk04)
