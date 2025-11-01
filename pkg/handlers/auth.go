package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/shivanshuprajapati212/http-server-go/internal/database"
	"github.com/shivanshuprajapati212/http-server-go/pkg/models"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	key   []byte = []byte("fsdf")
	t     *jwt.Token
	token string
)

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client, err := database.ConnectToMongoDB()
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(context.Background())
	coll := client.Database(database.DATABASE_NAME).Collection("user")

	result, err := coll.InsertOne(context.TODO(), user)
	if err != nil {
		panic(err)
	}

	fmt.Println(result)

	claims := jwt.MapClaims{"user": user}

	t = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = t.SignedString(key)
	if err != nil {
		panic(err)
	}

	fmt.Fprintf(w, "Authentication Token: %s", token)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User
	var userFound models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client, err := database.ConnectToMongoDB()
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(context.Background())
	coll := client.Database(database.DATABASE_NAME).Collection("user")

	filter := bson.D{{"email", user.Email}}

	result := coll.FindOne(context.TODO(), filter).Decode(&userFound)

	if result != nil {
		if result == mongo.ErrNoDocuments {
			fmt.Fprintln(w, "No Documents Found")
			return
		} else {
			panic(result)
		}
	}

	if user.Password != userFound.Password {

		fmt.Fprintln(w, "Invalid Credentials")
		return
	}

	res, _ := bson.MarshalExtJSON(userFound, false, false)
	fmt.Fprintln(w, string(res))
}
