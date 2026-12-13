//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.content

// jclass NotificationUtil extends Object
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
    return 0
    return 0
}
func NotificationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NotificationUtil__initFields(this)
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
func NotificationUtil__s_getInstance_0() int64 {
    NotificationUtil__clinit()
        return NotificationUtil__sget_SINGLETON()
    return 0
    return 0
}
func NotificationUtil__m_notify_3__pOSS(this int64, p_command int64, p_resource int64, p_message int64) int64 {
    var l_command int64 = p_command
    _ = l_command
    var l_resource int64 = p_resource
    _ = l_resource
    var l_message int64 = p_message
    _ = l_message
    return 0
    return 0
}

