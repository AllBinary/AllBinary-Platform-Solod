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
// jpackage org.allbinary.content
// jclass NotificationBuilderAPI23 extends NotificationBuilder
var NotificationBuilderAPI23__sinit int64 = 0
func NotificationBuilderAPI23__clinit() int64 {
	if (NotificationBuilderAPI23__sinit != 0) {
		return 0
	}
	NotificationBuilderAPI23__sinit = 1
	NotificationBuilder__clinit()
	return 0
	return 0
}
func NotificationBuilderAPI23__initFields(this int64) int64 {
	return 0
	return 0
}
func NotificationBuilderAPI23__init_0(this int64) int64 {
	NotificationBuilder__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return NotificationBuilderAPI23__initFields(this)
	return 0
}
func NotificationBuilderAPI23__new_0() int64 {
	NotificationBuilderAPI23__clinit()
	var this int64 = jnew(jcid_NotificationBuilderAPI23, jsize_NotificationBuilderAPI23)
	_ = this
	NotificationBuilderAPI23__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NotificationBuilderAPI23__m_build_5__pOOSOO(this int64, p_context int64, p_command int64, p_message int64, p_integer int64, p_pendingIntent int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	var l_command int64 = p_command
	_ = l_command
	var l_message int64 = p_message
	_ = l_message
	var l_integer int64 = p_integer
	_ = l_integer
	var l_pendingIntent int64 = p_pendingIntent
	_ = l_pendingIntent
	var l_notification int64 = jm_build_0(jm_setContentIntent_1__hO(jm_setContentText_1__hS(jm_setContentTitle_1__hS(jm_setWhen_1__hL(jm_setTicker_1__hS(jm_setSmallIcon_1__hI(Builder__new_1(l_context), jm_intValue_0(l_integer)), l_message), System__s_currentTimeMillis_0()), jm_getLabel_0(l_command)), l_message), l_pendingIntent))
	_ = l_notification
	if (jexc != 0) {
		return 0
	}
	return l_notification
	return 0
	return 0
}

