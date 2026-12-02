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
// jpackage org.allbinary.logic.communication.smtp.configuration.user.event
// jclass UserEmailEventsConfigurationData extends Object
var UserEmailEventsConfigurationData__sinit int64 = 0
var UserEmailEventsConfigurationData__sv_NAME int64 = 0
func UserEmailEventsConfigurationData__sget_NAME() int64 {
	UserEmailEventsConfigurationData__clinit()
	return UserEmailEventsConfigurationData__sv_NAME
	return 0
}
func UserEmailEventsConfigurationData__sset_NAME(v int64) int64 {
	UserEmailEventsConfigurationData__clinit()
	UserEmailEventsConfigurationData__sv_NAME = v
	return v
	return 0
}
func UserEmailEventsConfigurationData__clinit() int64 {
	if (UserEmailEventsConfigurationData__sinit != 0) {
		return 0
	}
	UserEmailEventsConfigurationData__sinit = 1
	Object__clinit()
	UserEmailEventsConfigurationData__sv_NAME = jr_literal(&jls_55576fca922b, "EMAIL_EVENTS_CONFIGURATION_NAME")
	return 0
	return 0
}
func UserEmailEventsConfigurationData__initFields(this int64) int64 {
	return 0
	return 0
}
func UserEmailEventsConfigurationData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfigurationData__initFields(this)
	return 0
	return 0
}
func UserEmailEventsConfigurationData__new_0() int64 {
	UserEmailEventsConfigurationData__clinit()
	var this int64 = jnew(jcid_UserEmailEventsConfigurationData, jsize_UserEmailEventsConfigurationData)
	_ = this
	UserEmailEventsConfigurationData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_55576fca922b int64 = 0

