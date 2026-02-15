package lib

import "strings"


func SearchPerson(users []string, keyword string) []string {

	search := []string{}

	for x:=range users{
		if strings.HasPrefix(  strings.ToLower(users[x]) , strings.ToLower(keyword) ){
			search = 	append(search, users[x])

		}

	}

	return  search
}