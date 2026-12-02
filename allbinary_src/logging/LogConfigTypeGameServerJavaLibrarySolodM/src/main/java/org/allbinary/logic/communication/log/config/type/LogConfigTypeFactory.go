//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.communication.log.config.type
// jclass LogConfigTypeFactory extends Object
// jfield LogConfigTypeFactory NO_DESCRIPTION INIT_SERVER LOBBY_SERVER GAME_SERVER GAME_SIMULATOR CUSTOM_TYPES
var LogConfigTypeFactory__sinit int64 = 0
var LogConfigTypeFactory__sv_instance int64 = 0
func LogConfigTypeFactory__sget_instance() int64 {
	LogConfigTypeFactory__clinit()
	return LogConfigTypeFactory__sv_instance
	return 0
}
func LogConfigTypeFactory__sset_instance(v int64) int64 {
	LogConfigTypeFactory__clinit()
	LogConfigTypeFactory__sv_instance = v
	return v
	return 0
}
func LogConfigTypeFactory__clinit() int64 {
	if (LogConfigTypeFactory__sinit != 0) {
		return 0
	}
	LogConfigTypeFactory__sinit = 1
	Object__clinit()
	LogConfigTypeFactory__sv_instance = LogConfigTypeFactory__new_0()
	return 0
	return 0
}
func LogConfigTypeFactory__initFields(this int64) int64 {
	LogConfigTypeFactory__uset_NO_DESCRIPTION(this, jr_literal(&jls_17bdae099a0c, "No Description"))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeFactory__uset_INIT_SERVER(this, LogConfigType__new_2(jr_literal(&jls_112264618b8c, "Init Server"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeFactory__uset_LOBBY_SERVER(this, LogConfigType__new_2(jr_literal(&jls_2a3c683db0dd, "Lobby Server"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeFactory__uset_GAME_SERVER(this, LogConfigType__new_2(jr_literal(&jls_f108562ff6bf, "Game Server"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeFactory__uset_GAME_SIMULATOR(this, LogConfigType__new_2(jr_literal(&jls_0e8794e96ee9, "Game Simulator"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeFactory__uset_CUSTOM_TYPES(this, LogConfigType__new_2(jr_literal(&jls_733e736430c7, "Custom Types"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigTypeFactory__s_getInstance_0() int64 {
	LogConfigTypeFactory__clinit()
	return LogConfigTypeFactory__sget_instance()
	return 0
	return 0
}
func LogConfigTypeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeFactory__initFields(this)
	jm_add_1__hO(LogConfigTypes__sget_LOGGING(), LogConfigTypeFactory__uget_INIT_SERVER(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigTypeFactory__new_0() int64 {
	LogConfigTypeFactory__clinit()
	var this int64 = jnew(jcid_LogConfigTypeFactory, jsize_LogConfigTypeFactory)
	_ = this
	LogConfigTypeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_17bdae099a0c int64 = 0
var jls_112264618b8c int64 = 0
var jls_2a3c683db0dd int64 = 0
var jls_f108562ff6bf int64 = 0
var jls_0e8794e96ee9 int64 = 0
var jls_733e736430c7 int64 = 0

