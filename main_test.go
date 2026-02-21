package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	clientID := 1

	cl, err := selectClient(db, clientID)
	require.NoError(t, err)
	assert.Equal(t, cl.ID, clientID)
	assert.NotEmpty(t, cl.Birthday)
	assert.NotEmpty(t, cl.Email)
	assert.NotEmpty(t, cl.FIO)
	assert.NotEmpty(t, cl.Login)
	// напиши тест здесь

}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	clientID := -1

	cl, err := selectClient(db, clientID)
	require.Error(t, err)
	assert.Equal(t, err, sql.ErrNoRows)
	assert.Empty(t, cl.Birthday)
	assert.Empty(t, cl.Email)
	assert.Empty(t, cl.FIO)
	assert.Empty(t, cl.Login)
	// напиши тест здесь
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	id, err := insertClient(db, cl)
	require.NoError(t, err)
	cl.ID = id
	clDB, err := selectClient(db, id)

	require.NoError(t, err)
	assert.Equal(t, cl.ID, clDB.ID)
	assert.Equal(t, cl.FIO, clDB.FIO)
	assert.Equal(t, cl.Login, clDB.Login)
	assert.Equal(t, cl.Birthday, clDB.Birthday)
	assert.Equal(t, cl.Email, clDB.Email)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	id, err := insertClient(db, cl)
	require.NoError(t, err)
	_, err = selectClient(db, id)
	require.NoError(t, err)
	err = deleteClient(db, id)
	require.NoError(t, err)
	_, err = selectClient(db, id)
	require.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)
}
