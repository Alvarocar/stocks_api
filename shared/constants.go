package shared

import "stocks_api/db"

var AllActions = [7]db.ActionType{
	db.ActionTypeDowngradedby,
	db.ActionTypeInitiatedby,
	db.ActionTypeTargetsetby,
	db.ActionTypeUpgradedby,
	db.ActionTypeTargetraisedby,
	db.ActionTypeReiteratedby,
	db.ActionTypeTargetloweredby,
}

var AllRatings = [19]db.RatingType{
	db.RatingTypePositive,
	db.RatingTypeOutperformer,
	db.RatingTypeSectorPerform,
	db.RatingTypeHold,
	db.RatingTypeSpeculativeBuy,
	db.RatingTypeOverweight,
	db.RatingTypeCautious,
	db.RatingTypeSell,
	db.RatingTypeMarketOutperform,
	db.RatingTypeUnderperform,
	db.RatingTypeOutperform,
	db.RatingTypeMarketPerform,
	db.RatingTypeInLine,
	db.RatingTypeSectorOutperform,
	db.RatingTypeBuy,
	db.RatingTypeEqualWeight,
	db.RatingTypeStrongBuy,
	db.RatingTypeUnderweight,
	db.RatingTypeNeutral,
}
