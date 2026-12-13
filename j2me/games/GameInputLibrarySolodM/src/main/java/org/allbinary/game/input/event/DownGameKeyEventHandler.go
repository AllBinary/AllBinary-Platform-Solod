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

// jclass DownGameKeyEventHandler extends DownGameKeyEventHandlerBase
// jfield DownGameKeyEventHandler playerInputIdFactory
var DownGameKeyEventHandler__sinit int64 = 0
var DownGameKeyEventHandler__sv_instance int64 = 0
func DownGameKeyEventHandler__sget_instance() int64 {
    DownGameKeyEventHandler__clinit()
    return DownGameKeyEventHandler__sv_instance
    return 0
}
func DownGameKeyEventHandler__sset_instance(v int64) int64 {
    DownGameKeyEventHandler__clinit()
    DownGameKeyEventHandler__sv_instance = v
    return v
    return 0
}
var DownGameKeyEventHandler__sv_instanceArray int64 = 0
func DownGameKeyEventHandler__sget_instanceArray() int64 {
    DownGameKeyEventHandler__clinit()
    return DownGameKeyEventHandler__sv_instanceArray
    return 0
}
func DownGameKeyEventHandler__sset_instanceArray(v int64) int64 {
    DownGameKeyEventHandler__clinit()
    DownGameKeyEventHandler__sv_instanceArray = v
    return v
    return 0
}
func DownGameKeyEventHandler__clinit() int64 {
    if (DownGameKeyEventHandler__sinit != 0) {
        return 0
    }
    DownGameKeyEventHandler__sinit = 1
    DownGameKeyEventHandlerBase__clinit()
    DownGameKeyEventHandler__sv_instance = DownGameKeyEventHandler__new_0()
    DownGameKeyEventHandler__sv_instanceArray = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(6), 0, DownGameKeyEventHandlerBase__new_0()), 1, DownGameKeyEventHandlerBase__new_0()), 2, DownGameKeyEventHandlerBase__new_0()), 3, DownGameKeyEventHandlerBase__new_0()), 4, DownGameKeyEventHandlerBase__new_0()), 5, DownGameKeyEventHandlerBase__new_0())
    return 0
    return 0
}
func DownGameKeyEventHandler__initFields(this int64) int64 {
    DownGameKeyEventHandler__uset_playerInputIdFactory(this, LocalPlayerInputIdFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DownGameKeyEventHandler__s_getInstance_0() int64 {
    DownGameKeyEventHandler__clinit()
        return DownGameKeyEventHandler__sget_instance()
    return 0
    return 0
}
func DownGameKeyEventHandler__m_getInstanceForDevice_1__pI(this int64, p_deviceId int64) int64 {
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_playerInputId int64 = jm_getPlayerForDevice_1__hI(DownGameKeyEventHandler__uget_playerInputIdFactory(this), l_deviceId)
        _ = l_playerInputId
        if (jexc != 0) {
    return 0
    }
        return jr_aget(DownGameKeyEventHandler__sget_instanceArray(), l_playerInputId)
    return 0
    return 0
}
func DownGameKeyEventHandler__m_getInstanceForPlayer_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        return jr_aget(DownGameKeyEventHandler__sget_instanceArray(), l_playerInputId)
    return 0
    return 0
}
func DownGameKeyEventHandler__init_0(this int64) int64 {
    DownGameKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DownGameKeyEventHandler__initFields(this)
    return 0
    return 0
}
func DownGameKeyEventHandler__new_0() int64 {
    DownGameKeyEventHandler__clinit()
    var this int64 = jnew(jcid_DownGameKeyEventHandler, jsize_DownGameKeyEventHandler)
    _ = this
    DownGameKeyEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DownGameKeyEventHandler__m_removeAllListeners_0(this int64) int64 {
        DownGameKeyEventHandlerBase__m_removeAllListeners_0(this)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(DownGameKeyEventHandler__sget_instanceArray()) - 1)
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
            jm_removeAllListeners_0(jr_aget(DownGameKeyEventHandler__sget_instanceArray(), l_index))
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
func DownGameKeyEventHandler__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        DownGameKeyEventHandlerBase__m_removeListenerSingleThreaded_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(DownGameKeyEventHandler__sget_instanceArray()) - 1)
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
            jm_removeListenerSingleThreaded_1__hO__xEventListenerInterface(jr_aget(DownGameKeyEventHandler__sget_instanceArray(), l_index), l_eventListenerInterface)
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
func DownGameKeyEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        DownGameKeyEventHandlerBase__m_removeListener_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(DownGameKeyEventHandler__sget_instanceArray()) - 1)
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
            jm_removeListener_1__hO__xEventListenerInterface(jr_aget(DownGameKeyEventHandler__sget_instanceArray(), l_index), l_eventListenerInterface)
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

