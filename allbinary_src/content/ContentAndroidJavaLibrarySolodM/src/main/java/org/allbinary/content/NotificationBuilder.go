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
// jclass NotificationBuilder extends Object
var NotificationBuilder__sinit int64 = 0
var NotificationBuilder__sv_NULL_NOTIFICATION_BUILDER int64 = 0
func NotificationBuilder__sget_NULL_NOTIFICATION_BUILDER() int64 {
	NotificationBuilder__clinit()
	return NotificationBuilder__sv_NULL_NOTIFICATION_BUILDER
	return 0
}
func NotificationBuilder__sset_NULL_NOTIFICATION_BUILDER(v int64) int64 {
	NotificationBuilder__clinit()
	NotificationBuilder__sv_NULL_NOTIFICATION_BUILDER = v
	return v
	return 0
}
func NotificationBuilder__clinit() int64 {
	if (NotificationBuilder__sinit != 0) {
		return 0
	}
	NotificationBuilder__sinit = 1
	Object__clinit()
	NotificationBuilder__sv_NULL_NOTIFICATION_BUILDER = NotificationBuilder__new_0()
	return 0
	return 0
}
func NotificationBuilder__initFields(this int64) int64 {
	return 0
	return 0
}
func NotificationBuilder__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return NotificationBuilder__initFields(this)
	return 0
}
func NotificationBuilder__new_0() int64 {
	NotificationBuilder__clinit()
	var this int64 = jnew(jcid_NotificationBuilder, jsize_NotificationBuilder)
	_ = this
	NotificationBuilder__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NotificationBuilder__m_build_5__pOOSOO(this int64, p_context int64, p_command int64, p_message int64, p_integer int64, p_pendingIntent int64) int64 {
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
	return NullParcelable__sget_NULL_PARCELABLE()
	return 0
	return 0
}

