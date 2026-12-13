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
// jpackage org.allbinary.game.input

// jclass LocalPlayerInputIdFactory extends Object
// jfield LocalPlayerInputIdFactory logUtil MAX_NUMBER_OF_PLAYERS MAX_FAST_DEVICEID deviceIdToplayerId playerIdToDeviceId playersInPlay totalDevicesMapped
var LocalPlayerInputIdFactory__sinit int64 = 0
var LocalPlayerInputIdFactory__sv_instance int64 = 0
func LocalPlayerInputIdFactory__sget_instance() int64 {
    LocalPlayerInputIdFactory__clinit()
    return LocalPlayerInputIdFactory__sv_instance
    return 0
}
func LocalPlayerInputIdFactory__sset_instance(v int64) int64 {
    LocalPlayerInputIdFactory__clinit()
    LocalPlayerInputIdFactory__sv_instance = v
    return v
    return 0
}
func LocalPlayerInputIdFactory__clinit() int64 {
    if (LocalPlayerInputIdFactory__sinit != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__sinit = 1
    Object__clinit()
    LocalPlayerInputIdFactory__sv_instance = LocalPlayerInputIdFactory__new_0()
    return 0
    return 0
}
func LocalPlayerInputIdFactory__initFields(this int64) int64 {
    LocalPlayerInputIdFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__uset_MAX_NUMBER_OF_PLAYERS(this, 6)
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__uset_MAX_FAST_DEVICEID(this, 65)
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__uset_deviceIdToplayerId(this, jr_newArray(LocalPlayerInputIdFactory__uget_MAX_FAST_DEVICEID(this)))
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__uset_playerIdToDeviceId(this, jr_newArray(LocalPlayerInputIdFactory__uget_MAX_NUMBER_OF_PLAYERS(this)))
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__uset_playersInPlay(this, jr_newArray(LocalPlayerInputIdFactory__uget_MAX_NUMBER_OF_PLAYERS(this)))
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__uset_totalDevicesMapped(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LocalPlayerInputIdFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LocalPlayerInputIdFactory__initFields(this)
        {
            var l_index int64 = ji(jr_alen(LocalPlayerInputIdFactory__uget_deviceIdToplayerId(this)) - 1)
        _ = l_index
            var jfirst_N67697 bool = true
_ = jfirst_N67697
            for {
                if (!jfirst_N67697) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N67697 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(LocalPlayerInputIdFactory__uget_deviceIdToplayerId(this), l_index, (-1))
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
func LocalPlayerInputIdFactory__new_0() int64 {
    LocalPlayerInputIdFactory__clinit()
    var this int64 = jnew(jcid_LocalPlayerInputIdFactory, jsize_LocalPlayerInputIdFactory)
    _ = this
    LocalPlayerInputIdFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LocalPlayerInputIdFactory__s_getInstance_0() int64 {
    LocalPlayerInputIdFactory__clinit()
        return LocalPlayerInputIdFactory__sget_instance()
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_getDeviceId_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        return jr_aget(LocalPlayerInputIdFactory__uget_playerIdToDeviceId(this), l_playerInputId)
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_getPlayerForDevice_1__pI(this int64, p_deviceId int64) int64 {
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        var l_index int64 = 0
        _ = l_index
        if jt(jb(l_deviceId < LocalPlayerInputIdFactory__uget_MAX_FAST_DEVICEID(this))) {
            var l_playerInputId int64 = jr_aget(LocalPlayerInputIdFactory__uget_deviceIdToplayerId(this), l_deviceId)
            _ = l_playerInputId
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_playerInputId != (-1))) {
                return l_playerInputId
            }
        } else {
            {
                l_index = ji(LocalPlayerInputIdFactory__uget_totalDevicesMapped(this) - 1)
                var jfirst_N68032 bool = true
_ = jfirst_N68032
                for {
                    if (!jfirst_N68032) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N68032 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                if jt(jb(jr_aget(LocalPlayerInputIdFactory__uget_playerIdToDeviceId(this), l_index) == l_deviceId)) {
                    return l_index
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        l_index = LocalPlayerInputIdFactory__uget_totalDevicesMapped(this)
        if jt(jb(l_deviceId < LocalPlayerInputIdFactory__uget_MAX_FAST_DEVICEID(this))) {
            jr_aset(LocalPlayerInputIdFactory__uget_deviceIdToplayerId(this), l_deviceId, l_index)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_putF_3__hSOS(LocalPlayerInputIdFactory__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_dd3cd043e66e, "Added DeviceId: ")), l_deviceId), jr_literal(&jls_d75537a0f338, " beyond fast Id list"))), this, jr_literal(&jls_32bec1cf6e9b, "getPlayerForDevice"))
            if (jexc != 0) {
    return 0
    }
        }
        jr_aset(LocalPlayerInputIdFactory__uget_playerIdToDeviceId(this), l_index, l_deviceId)
        if (jexc != 0) {
    return 0
    }
        jm_addPlayer_1__hI(AnalogLocationInputFactory__s_getInstance_0(), LocalPlayerInputIdFactory__uget_totalDevicesMapped(this))
        if (jexc != 0) {
    return 0
    }
        LocalPlayerInputIdFactory__uset_totalDevicesMapped(this, ji(LocalPlayerInputIdFactory__uget_totalDevicesMapped(this) + 1))
        jm_putF_3__hSOS(LocalPlayerInputIdFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_dd3cd043e66e, "Added DeviceId: ")), l_deviceId), jr_literal(&jls_9ebda68ba89a, " at: ")), l_index), jr_literal(&jls_7f0d90f878ec, " Total: ")), LocalPlayerInputIdFactory__uget_totalDevicesMapped(this))), this, jr_literal(&jls_32bec1cf6e9b, "getPlayerForDevice"))
        if (jexc != 0) {
    return 0
    }
        return l_index
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_getTotalDevicesInPlay_0(this int64) int64 {
        var l_total int64 = 0
        _ = l_total
        {
            var l_index int64 = ji(LocalPlayerInputIdFactory__uget_totalDevicesMapped(this) - 1)
        _ = l_index
            var jfirst_N68841 bool = true
_ = jfirst_N68841
            for {
                if (!jfirst_N68841) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68841 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jb(jr_aget(LocalPlayerInputIdFactory__uget_playersInPlay(this), l_index) == 1)) {
                l_total = ji(l_total + 1)
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_total
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_isPlayerInPlay_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        return jr_aget(LocalPlayerInputIdFactory__uget_playersInPlay(this), l_playerInputId)
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_setPlayerInPlay_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        jm_putF_3__hSOS(LocalPlayerInputIdFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_6a8cdc772616, "Setting PlayerInPlay with playerInputId: ")), l_playerInputId)), this, jr_literal(&jls_cb501232ddbe, "setPlayerInPlay"))
        if (jexc != 0) {
    return 0
    }
        jr_aset(LocalPlayerInputIdFactory__uget_playersInPlay(this), l_playerInputId, 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_setPlayerOutOfPlay_1__pI(this int64, p_playerInputId int64) int64 {
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        jm_putF_3__hSOS(LocalPlayerInputIdFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_f266587ca12f, "Setting PlayerOutOfPlay with playerInputId: ")), l_playerInputId)), this, jr_literal(&jls_78b0936a2e3b, "setPlayerOutOfPlay"))
        if (jexc != 0) {
    return 0
    }
        jr_aset(LocalPlayerInputIdFactory__uget_playersInPlay(this), l_playerInputId, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LocalPlayerInputIdFactory__m_getPlayersInPlay_0(this int64) int64 {
        return LocalPlayerInputIdFactory__uget_playersInPlay(this)
    return 0
    return 0
}
var jls_dd3cd043e66e int64 = 0
var jls_d75537a0f338 int64 = 0
var jls_32bec1cf6e9b int64 = 0
var jls_9ebda68ba89a int64 = 0
var jls_7f0d90f878ec int64 = 0
var jls_6a8cdc772616 int64 = 0
var jls_cb501232ddbe int64 = 0
var jls_f266587ca12f int64 = 0
var jls_78b0936a2e3b int64 = 0

