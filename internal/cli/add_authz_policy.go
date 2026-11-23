package cli // import "admin-console/internal/cli"
import (
	"admin-console/internal/storage"
	"log/slog"
	"strconv"
	"strings"
)

func addAuthorizationPolicy(store *storage.Storage, username, rule string) {
	user, err := store.UserByUsername(username)
	if err != nil {
		printErrorAndExit(err)
	}

	if user == nil {
		slog.Warn("User does not exist",
			slog.String("user_name", username),
		)
		return
	}

	ruleParts := strings.Split(rule, ",")
	if len(ruleParts) != 2 {
		slog.Warn("The format of rule is incorrect",
			slog.String("rule", rule),
		)
		return
	}

	var ruleArray []string
	ruleArray = append(ruleArray, strconv.FormatInt(user.UserID, 10))
	for _, rulePart := range ruleParts {
		rulePart = strings.TrimSpace(rulePart)
		ruleArray = append(ruleArray, rulePart)
	}

	_, err = store.AddPolicy(ruleArray)
	if err != nil {
		printErrorAndExit(err)
	}

}
