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
// jpackage org.allbinary.game.input.event

// jclass UpGameKeyEventHandler extends UpGameKeyEventHandlerBase
// jfield UpGameKeyEventHandler playerInputIdFactory
var UpGameKeyEventHandler__sinit int64 = 0
var UpGameKeyEventHandler__sv_instance int64 = 0
func UpGameKeyEventHandler__sget_instance() int64 {
    UpGameKeyEventHandler__clinit()
    return UpGameKeyEventHandler__sv_instance
    return 0
}
func UpGameKeyEventHandler__sset_instance(v int64) int64 {
    UpGameKeyEventHandler__clinit()
    UpGameKeyEventHandler__sv_instance = v
    return v
    return 0
}
var UpGameKeyEventHandler__sv_instanceArray int64 = 0
func UpGameKeyEventHandler__sget_instanceArray() int64 {
    UpGameKeyEventHandler__clinit()
    return UpGameKeyEventHandler__sv_instanceArray
    return 0
}
func UpGameKeyEventHandler__sset_instanceArray(v int64) int64 {
    UpGameKeyEventHandler__clinit()
    UpGameKeyEventHandler__sv_instanceArray = v
    return v
    return 0
}
func UpGameKeyEventHandler__clinit() int64 {
    if (UpGameKeyEventHandler__sinit != 0) {
        return 0
    }
    UpGameKeyEventHandler__sinit = 1
    UpGameKeyEventHandlerBase__clinit()
    UpGameKeyEventHandler__sv_instance = UpGameKeyEventHandler__new_0()
    UpGameKeyEventHandler__sv_instanceArray = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(6), 0, UpGameKeyEventHandlerBase__new_0()), 1, UpGameKeyEventHandlerBase__new_0()), 2, UpGameKeyEventHandlerBase__new_0()), 3, UpGameKeyEventHandlerBase__new_0()), 4, UpGameKeyEventHandlerBase__new_0()), 5, UpGameKeyEventHandlerBase__new_0())
    return 0
    return 0
}
func UpGameKeyEventHandler__initFields(this int64) int64 {
    UpGameKeyEventHandler__uset_playerInputIdFactory(this, LocalPlayerInputIdFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UpGameKeyEventHandler__s_getInstance_0() int64 {
    UpGameKeyEventHandler__clinit()
        return UpGameKeyEventHandler__sget_instance()
    return 0
    return 0
}
func UpGameKeyEventHandler__m_getInstanceForDevice_1__pI(this int64, p_deviceId int64) int64 {
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_playerInputId int64 = jm_getPlayerForDevice_1__hI(UpGameKeyEventHandler__uget_playerInputIdFactory(this), l_deviceId)
        _ = l_playerInputId
        if (jexc != 0) {
    return 0
    }
        return jr_aget(UpGameKeyEventHandler__sget_instanceArray(), l_playerInputId)
    return 0
    return 0
}
func UpGameKeyEventHandler__m_getInstanceForPlayer_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        return jr_aget(UpGameKeyEventHandler__sget_instanceArray(), l_playerInputId)
    return 0
    return 0
}
func UpGameKeyEventHandler__init_0(this int64) int64 {
    UpGameKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UpGameKeyEventHandler__initFields(this)
    return 0
    return 0
}
func UpGameKeyEventHandler__new_0() int64 {
    UpGameKeyEventHandler__clinit()
    var this int64 = jnew(jcid_UpGameKeyEventHandler, jsize_UpGameKeyEventHandler)
    _ = this
    UpGameKeyEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpGameKeyEventHandler__m_removeAllListeners_0(this int64) int64 {
        UpGameKeyEventHandlerBase__m_removeAllListeners_0(this)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(UpGameKeyEventHandler__sget_instanceArray()) - 1)
        _ = l_index
            var jfirst_N67439 bool = true
_ = jfirst_N67439
            for {
                if (!jfirst_N67439) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N67439 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_removeAllListeners_0(jr_aget(UpGameKeyEventHandler__sget_instanceArray(), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpGameKeyEventHandler__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        UpGameKeyEventHandlerBase__m_removeListenerSingleThreaded_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(UpGameKeyEventHandler__sget_instanceArray()) - 1)
        _ = l_index
            var jfirst_N67640 bool = true
_ = jfirst_N67640
            for {
                if (!jfirst_N67640) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N67640 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_removeListenerSingleThreaded_1__hO__xEventListenerInterface(jr_aget(UpGameKeyEventHandler__sget_instanceArray(), l_index), l_eventListenerInterface)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpGameKeyEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        UpGameKeyEventHandlerBase__m_removeListener_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(UpGameKeyEventHandler__sget_instanceArray()) - 1)
        _ = l_index
            var jfirst_N67872 bool = true
_ = jfirst_N67872
            for {
                if (!jfirst_N67872) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N67872 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_removeListener_1__hO__xEventListenerInterface(jr_aget(UpGameKeyEventHandler__sget_instanceArray(), l_index), l_eventListenerInterface)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

