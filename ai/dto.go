package ai

type AiRecognizedBarrelItem struct {
	SellerName string `json:"seller_name" jsonschema_description:"Minecraft username of the seller. If no seller name is present, return 'None'"`
	ItemName   string `json:"item_name" jsonschema_description:"Normalized Minecraft item name without emojis, extra symbols, or quantity information"`
	Quantity   int32  `json:"quantity" jsonschema_description:"Total number of items. Convert stacks to items (1 stack = 64 items)"`
	Price      int32  `json:"price" jsonschema_description:"Price of items. If input contains blocks, convert them to single items (1 block = 9 diamonds)"`
	TypeName   string `json:"type_name" jsonschema_description:"Item category" jsonschema:"enum=building blocks, enum=colored blocks, enum=natural blocks, enum=functional blocks, enum=redstone blocks, enum=tools & utilities, enum=combat, enum=food & drinks, enum=ingredients, enum=spawn eggs,enum=other"`
}