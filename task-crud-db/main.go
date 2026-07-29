package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"task-crud-db/db"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func main() {
	ctx := context.Background()

	shutdown, err := initTracer(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error initializing tracer:", err)
	}
	defer shutdown(ctx)
	tracer := otel.Tracer("task-crud-db")

	dsn := "postgres://taskuser:taskpass@localhost:5432/taskdb?sslmode=disable"

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error creating pool:", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := db.New(pool)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	fmt.Println("connected to postgres!")

	ctx, rootSpan := tracer.Start(ctx, "task-crud-workflow")
	defer rootSpan.End()

	createCtx, span := tracer.Start(ctx, "create-task")
	task, err := queries.CreateTask(createCtx, "Task with tracing")
	span.End()

	//task, err := queries.CreateTask(ctx, "SQLC generated task")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error creating task:", err)
		return
	}
	getCtx, span := tracer.Start(ctx, "get-task")
	t, err := queries.GetTask(getCtx, task.ID)
	span.End()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error to get task:", err)
		return
	}
	fmt.Println("Get Tasked: ", t)

	updateCtx, span := tracer.Start(ctx, "update-task")
	params := db.UpdateTaskParams{ID: t.ID, Title: "cuidados pessoais", Done: true}
	t2, err := queries.UpdateTask(updateCtx, params)
	span.End()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error to update task:", err)
		return
	}
	fmt.Println("Updated Task: ", t2)

	listCtx, span := tracer.Start(ctx, "list-task")
	tasks, err := queries.ListTasks(listCtx)
	span.End()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error to list task:", err)
		return
	}
	for _, t3 := range tasks {
		fmt.Printf("%+v\n", t3)
	}

	deleteCtx, span := tracer.Start(ctx, "delete-task")
	i, err := queries.DeleteTask(deleteCtx, t.ID)
	span.End()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error to list task:", err)
		return
	}
	fmt.Println("Deleted Task: ", i)

	getCtx2, span := tracer.Start(ctx, "get-task-after-delete")
	span.SetAttributes(attribute.Int("task.id", int(t.ID)))
	_, err = queries.GetTask(getCtx2, t.ID)
	fmt.Println("matches pgx.ErrNoRows:", errors.Is(err, pgx.ErrNoRows))
	fmt.Println("matches sql.ErrNoRows:", errors.Is(err, sql.ErrNoRows))
	if err != nil {
		fmt.Println("get after delete:", err) // esperado: sql.ErrNoRows
		span.RecordError(err)
		span.SetStatus(codes.Error, "task not found")
	}
	span.End()

	deleteCtx2, span := tracer.Start(ctx, "delete-task-2")
	span.SetAttributes(attribute.Int("task.id", int(t.ID)))
	affected, err := queries.DeleteTask(deleteCtx2, t.ID)
	if err != nil {
		fmt.Println("delete again:", err) // esperado: tas
		span.RecordError(err)
		span.SetStatus(codes.Error, "task not found") // k N not found
	}
	span.End()
	if affected == 0 {
		fmt.Println("delete again: task", t.ID, "not found")
		span.SetStatus(codes.Error, "task not found")
		span.SetAttributes(attribute.Bool("task.found", false))
	}
}
