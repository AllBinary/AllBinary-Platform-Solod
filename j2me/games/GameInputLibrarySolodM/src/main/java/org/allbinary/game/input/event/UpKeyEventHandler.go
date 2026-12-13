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

// jclass UpKeyEventHandler extends UpKeyEventHandlerBase
// jfield UpKeyEventHandler playerInputIdFactory
var UpKeyEventHandler__sinit int64 = 0
var UpKeyEventHandler__sv_instance int64 = 0
func UpKeyEventHandler__sget_instance() int64 {
    UpKeyEventHandler__clinit()
    return UpKeyEventHandler__sv_instance
    return 0
}
func UpKeyEventHandler__sset_instance(v int64) int64 {
    UpKeyEventHandler__clinit()
    UpKeyEventHandler__sv_instance = v
    return v
    return 0
}
var UpKeyEventHandler__sv_instanceArray int64 = 0
func UpKeyEventHandler__sget_instanceArray() int64 {
    UpKeyEventHandler__clinit()
    return UpKeyEventHandler__sv_instanceArray
    return 0
}
func UpKeyEventHandler__sset_instanceArray(v int64) int64 {
    UpKeyEventHandler__clinit()
    UpKeyEventHandler__sv_instanceArray = v
    return v
    return 0
}
func UpKeyEventHandler__clinit() int64 {
    if (UpKeyEventHandler__sinit != 0) {
        return 0
    }
    UpKeyEventHandler__sinit = 1
    UpKeyEventHandlerBase__clinit()
    UpKeyEventHandler__sv_instance = UpKeyEventHandler__new_0()
    UpKeyEventHandler__sv_instanceArray = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(6), 0, UpKeyEventHandlerBase__new_0()), 1, UpKeyEventHandlerBase__new_0()), 2, UpKeyEventHandlerBase__new_0()), 3, UpKeyEventHandlerBase__new_0()), 4, UpKeyEventHandlerBase__new_0()), 5, UpKeyEventHandlerBase__new_0())
    return 0
    return 0
}
func UpKeyEventHandler__initFields(this int64) int64 {
    UpKeyEventHandler__uset_playerInputIdFactory(this, LocalPlayerInputIdFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UpKeyEventHandler__s_getInstance_0() int64 {
    UpKeyEventHandler__clinit()
        return UpKeyEventHandler__sget_instance()
    return 0
    return 0
}
func UpKeyEventHandler__m_getInstanceForDevice_1__pI(this int64, p_deviceId int64) int64 {
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_playerInputId int64 = jm_getPlayerForDevice_1__hI(UpKeyEventHandler__uget_playerInputIdFactory(this), l_deviceId)
        _ = l_playerInputId
        if (jexc != 0) {
    return 0
    }
        return jr_aget(UpKeyEventHandler__sget_instanceArray(), l_playerInputId)
    return 0
    return 0
}
func UpKeyEventHandler__m_getInstanceForPlayer_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        return jr_aget(UpKeyEventHandler__sget_instanceArray(), l_playerInputId)
    return 0
    return 0
}
func UpKeyEventHandler__init_0(this int64) int64 {
    UpKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UpKeyEventHandler__initFields(this)
    return 0
    return 0
}
func UpKeyEventHandler__new_0() int64 {
    UpKeyEventHandler__clinit()
    var this int64 = jnew(jcid_UpKeyEventHandler, jsize_UpKeyEventHandler)
    _ = this
    UpKeyEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpKeyEventHandler__m_removeAllListeners_0(this int64) int64 {
        UpKeyEventHandlerBase__m_removeAllListeners_0(this)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(UpKeyEventHandler__sget_instanceArray()) - 1)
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
            jm_removeAllListeners_0(jr_aget(UpKeyEventHandler__sget_instanceArray(), l_index))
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
func UpKeyEventHandler__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        UpKeyEventHandlerBase__m_removeListenerSingleThreaded_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(UpKeyEventHandler__sget_instanceArray()) - 1)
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
            jm_removeListenerSingleThreaded_1__hO__xEventListenerInterface(jr_aget(UpKeyEventHandler__sget_instanceArray(), l_index), l_eventListenerInterface)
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
func UpKeyEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        UpKeyEventHandlerBase__m_removeListener_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(UpKeyEventHandler__sget_instanceArray()) - 1)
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
            jm_removeListener_1__hO__xEventListenerInterface(jr_aget(UpKeyEventHandler__sget_instanceArray(), l_index), l_eventListenerInterface)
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

