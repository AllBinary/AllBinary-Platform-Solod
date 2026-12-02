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
// jclass NotificationUtil extends Object
// jfield NotificationUtil logUtil notificationManager notificationBuilder
var NotificationUtil__sinit int64 = 0
var NotificationUtil__sv_SINGLETON int64 = 0
func NotificationUtil__sget_SINGLETON() int64 {
	NotificationUtil__clinit()
	return NotificationUtil__sv_SINGLETON
	return 0
}
func NotificationUtil__sset_SINGLETON(v int64) int64 {
	NotificationUtil__clinit()
	NotificationUtil__sv_SINGLETON = v
	return v
	return 0
}
func NotificationUtil__clinit() int64 {
	if (NotificationUtil__sinit != 0) {
		return 0
	}
	NotificationUtil__sinit = 1
	Object__clinit()
	NotificationUtil__sv_SINGLETON = NotificationUtil__new_0()
	return 0
	return 0
}
func NotificationUtil__initFields(this int64) int64 {
	NotificationUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	NotificationUtil__uset_notificationManager(this, jm_getSystemService_1__hU(jm_getContext_0(ResourceUtil__s_getInstance_0()), Context__sget_NOTIFICATION_SERVICE()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NotificationUtil__s_getInstance_0() int64 {
	NotificationUtil__clinit()
	return NotificationUtil__sget_SINGLETON()
	return 0
	return 0
}
func NotificationUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NotificationUtil__initFields(this)
	var l_SDK_VERSION int64 = jm_getVersion_0(AndroidInfoFactory__s_getInstance_0())
	_ = l_SDK_VERSION
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_SDK_VERSION > 22))) {
		NotificationUtil__uset_notificationBuilder(this, NotificationBuilderAPI23__new_0())
		if (jexc != 0) {
			return 0
		}
	} else {
		NotificationUtil__uset_notificationBuilder(this, NotificationBuilder__sget_NULL_NOTIFICATION_BUILDER())
	}
	return 0
	return 0
}
func NotificationUtil__new_0() int64 {
	NotificationUtil__clinit()
	var this int64 = jnew(jcid_NotificationUtil, jsize_NotificationUtil)
	_ = this
	NotificationUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NotificationUtil__m_notify_3__pOSS(this int64, p_command int64, p_resource int64, p_message int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	var l_resource int64 = p_resource
	_ = l_resource
	var l_message int64 = p_message
	_ = l_message
	var l_context int64 = jm_getContext_0(ResourceUtil__s_getInstance_0())
	_ = l_context
	if (jexc != 0) {
		return 0
	}
	var l_intent int64 = jm_getIntent_1__hO(CommandUriAction__s_getInstance_0(), l_command)
	_ = l_intent
	if (jexc != 0) {
		return 0
	}
	var l_integer int64 = jm_getResourceId_1__hS(ResourceUtil__s_getInstance_0(), l_resource)
	_ = l_integer
	if (jexc != 0) {
		return 0
	}
	var l_FLAG_IMMUTABLE int64 = jishl(1, 26)
	_ = l_FLAG_IMMUTABLE
	var l_SDK_VERSION int64 = jm_getVersion_0(AndroidInfoFactory__s_getInstance_0())
	_ = l_SDK_VERSION
	if (jexc != 0) {
		return 0
	}
	var jtmp3 int64 = l_intent
	var jtmp2 int64 = l_context
	var jif1 int64 = 0
	if jt(jb((l_SDK_VERSION > 22))) {
		jif1 = l_FLAG_IMMUTABLE
	} else {
		jif1 = 0
	}
	var l_pendingIntent int64 = PendingIntent__s_getActivity_4__hOIOI(jtmp2, 0, jtmp3, jif1)
	_ = l_pendingIntent
	if (jexc != 0) {
		return 0
	}
	if jt(jb((NotificationUtil__uget_notificationBuilder(this) == 0))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(NotificationUtil__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_NOT_IMPLEMENTED(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	jm_build_5__hOOSOO(NotificationUtil__uget_notificationBuilder(this), l_context, l_command, l_message, l_integer, l_pendingIntent)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

