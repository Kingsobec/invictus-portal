package handlers

import "github.com/Kingsobec/invictus-portal/server/models"

func calculateGrade(course models.Courses) string {
	score := course.Score
	if course.Department == "PCT" && (course.Code == 224 || course.Code == 422) {
		if score >= 70 {
			return "A"
		} else if score >= 60 {
			return "B"
		} else {
			return "F"
		}
	} else {
		if score >= 70 {
			return "A"
		} else if score >= 60 {
			return "B"
		} else if score >= 50 {
			return "C"
		} else {
			return "F"
		}
	}
}

func calculatePoint(course models.Courses) int {
	switch course.Grade {
	case "A":
		return 5 * course.UnitLoad
	case "B":
		return 4 * course.UnitLoad
	case "C":
		return 3 * course.UnitLoad
	case "F":
		return 0
	default:
		return 0
	}
}

