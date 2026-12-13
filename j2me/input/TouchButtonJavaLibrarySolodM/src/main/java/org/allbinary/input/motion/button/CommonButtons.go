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
// jpackage org.allbinary.input.motion.button

// jclass CommonButtons extends Object
// jfield CommonButtons STANDARD_BUTTON_SIZE NORMAL_BUTTON LARGE_BUTTON
var CommonButtons__sinit int64 = 0
var CommonButtons__sv_instance int64 = 0
func CommonButtons__sget_instance() int64 {
    CommonButtons__clinit()
    return CommonButtons__sv_instance
    return 0
}
func CommonButtons__sset_instance(v int64) int64 {
    CommonButtons__clinit()
    CommonButtons__sv_instance = v
    return v
    return 0
}
func CommonButtons__clinit() int64 {
    if (CommonButtons__sinit != 0) {
        return 0
    }
    CommonButtons__sinit = 1
    Object__clinit()
    CommonButtons__sv_instance = CommonButtons__new_0()
    return 0
    return 0
}
func CommonButtons__initFields(this int64) int64 {
    return 0
    return 0
}
func CommonButtons__s_getInstance_0() int64 {
    CommonButtons__clinit()
        return CommonButtons__sget_instance()
    return 0
    return 0
}
func CommonButtons__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CommonButtons__initFields(this)
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        var l_commonButtonSize int64 = 128
        _ = l_commonButtonSize
        for jt(jb(l_commonButtonSize > 64)) {
            var l_totalColumns int64 = jidiv(jm_getLastWidth_0(l_displayInfo), l_commonButtonSize)
            _ = l_totalColumns
            if (jexc != 0) {
    break
    }
            var l_totalRows int64 = jidiv(jm_getLastHeight_0(l_displayInfo), l_commonButtonSize)
            _ = l_totalRows
            if (jexc != 0) {
    break
    }
            var l_max int64 = l_totalColumns
            _ = l_max
            if jt(jb(l_totalRows > l_max)) {
                l_max = l_totalRows
            }
            if jt(jb(l_max > 9)) {
                break
            }
            l_commonButtonSize = jishr(l_commonButtonSize, 1)
        }
        if (jexc != 0) {
    return 0
    }
        CommonButtons__uset_STANDARD_BUTTON_SIZE(this, l_commonButtonSize)
        CommonButtons__uset_NORMAL_BUTTON(this, Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), CommonButtons__uget_STANDARD_BUTTON_SIZE(this), CommonButtons__uget_STANDARD_BUTTON_SIZE(this)))
        if (jexc != 0) {
    return 0
    }
        CommonButtons__uset_LARGE_BUTTON(this, Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), jishl(CommonButtons__uget_STANDARD_BUTTON_SIZE(this), 1), jishl(CommonButtons__uget_STANDARD_BUTTON_SIZE(this), 1)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CommonButtons__new_0() int64 {
    CommonButtons__clinit()
    var this int64 = jnew(jcid_CommonButtons, jsize_CommonButtons)
    _ = this
    CommonButtons__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

