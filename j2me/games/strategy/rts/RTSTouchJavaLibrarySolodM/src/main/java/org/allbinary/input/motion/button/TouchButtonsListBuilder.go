// 
// AllBinary Open License Version 1 
// Copyright (c) 2007 AllBinary 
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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonsListBuilder extends BaseTouchInput
// jfield TouchButtonsListBuilder baseTouchInputList
var TouchButtonsListBuilder__sinit int64 = 0
func TouchButtonsListBuilder__clinit() int64 {
    if (TouchButtonsListBuilder__sinit != 0) {
        return 0
    }
    TouchButtonsListBuilder__sinit = 1
    BaseTouchInput__clinit()
    return 0
    return 0
}
func TouchButtonsListBuilder__initFields(this int64) int64 {
    TouchButtonsListBuilder__uset_baseTouchInputList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchButtonsListBuilder__init_0(this int64) int64 {
    BaseTouchInput__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TouchButtonsListBuilder__initFields(this)
    return 0
}
func TouchButtonsListBuilder__new_0() int64 {
    TouchButtonsListBuilder__clinit()
    var this int64 = jnew(jcid_TouchButtonsListBuilder, jsize_TouchButtonsListBuilder)
    _ = this
    TouchButtonsListBuilder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchButtonsListBuilder__m_addList_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_size int64 = jm_size_0(TouchButtonsListBuilder__uget_baseTouchInputList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_baseTouchInput int64 = 0
        _ = l_baseTouchInput
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66811 bool = true
_ = jfirst_N66811
            for {
                if (!jfirst_N66811) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66811 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_baseTouchInput = jm_get_1__hI(TouchButtonsListBuilder__uget_baseTouchInputList(this), l_index)
            if (jexc != 0) {
    break
    }
            jm_addAllList_1__hU(l_list, jm_getList_0(l_baseTouchInput))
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
func TouchButtonsListBuilder__m_add_1__pO(this int64, p_baseTouchInput int64) int64 {
    var l_baseTouchInput int64 = p_baseTouchInput
    _ = l_baseTouchInput
        jm_add_1__hO__xBaseTouchInput(TouchButtonsListBuilder__uget_baseTouchInputList(this), l_baseTouchInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

