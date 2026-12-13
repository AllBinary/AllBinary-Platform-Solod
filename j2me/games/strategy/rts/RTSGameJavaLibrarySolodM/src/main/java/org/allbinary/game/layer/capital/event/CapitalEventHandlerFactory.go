// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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
// jpackage org.allbinary.game.layer.capital.event

// jclass CapitalEventHandlerFactory extends Object
var CapitalEventHandlerFactory__sinit int64 = 0
var CapitalEventHandlerFactory__sv_capitalEventHandlerArray int64 = 0
func CapitalEventHandlerFactory__sget_capitalEventHandlerArray() int64 {
    CapitalEventHandlerFactory__clinit()
    return CapitalEventHandlerFactory__sv_capitalEventHandlerArray
    return 0
}
func CapitalEventHandlerFactory__sset_capitalEventHandlerArray(v int64) int64 {
    CapitalEventHandlerFactory__clinit()
    CapitalEventHandlerFactory__sv_capitalEventHandlerArray = v
    return v
    return 0
}
func CapitalEventHandlerFactory__clinit() int64 {
    if (CapitalEventHandlerFactory__sinit != 0) {
        return 0
    }
    CapitalEventHandlerFactory__sinit = 1
    Object__clinit()
    CapitalEventHandlerFactory__sv_capitalEventHandlerArray = jr_newArray(10)
        {
            var l_index int64 = ji(jr_alen(CapitalEventHandlerFactory__sget_capitalEventHandlerArray()) - 1)
        _ = l_index
            var jfirst_N68855 bool = true
_ = jfirst_N68855
            for {
                if (!jfirst_N68855) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68855 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(CapitalEventHandlerFactory__sget_capitalEventHandlerArray(), l_index, CapitalEventHandler__new_0())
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
func CapitalEventHandlerFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func CapitalEventHandlerFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CapitalEventHandlerFactory__initFields(this)
    return 0
}
func CapitalEventHandlerFactory__new_0() int64 {
    CapitalEventHandlerFactory__clinit()
    var this int64 = jnew(jcid_CapitalEventHandlerFactory, jsize_CapitalEventHandlerFactory)
    _ = this
    CapitalEventHandlerFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CapitalEventHandlerFactory__s_getInstance_1__pO(p_groupInterface int64) int64 {
    CapitalEventHandlerFactory__clinit()
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
        var l_groupId int64 = jm_getGroupId_0(l_groupInterface)
        _ = l_groupId
        if (jexc != 0) {
    return 0
    }
        return jr_aget(CapitalEventHandlerFactory__sget_capitalEventHandlerArray(), l_groupId)
    return 0
    return 0
}
func CapitalEventHandlerFactory__s_removeAll_0() int64 {
    CapitalEventHandlerFactory__clinit()
        {
            var l_index int64 = ji(jr_alen(CapitalEventHandlerFactory__sget_capitalEventHandlerArray()) - 1)
        _ = l_index
            var jfirst_N69154 bool = true
_ = jfirst_N69154
            for {
                if (!jfirst_N69154) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69154 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_removeAllListeners_0(jr_aget(CapitalEventHandlerFactory__sget_capitalEventHandlerArray(), l_index))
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

