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
// jpackage org.allbinary.graphics.color

// jclass SmallBasicColorCacheFactory extends Object
// jfield SmallBasicColorCacheFactory SIZE INDEX_TO_COLOR BASIC_COLOR_ARRAY colorIndex
var SmallBasicColorCacheFactory__sinit int64 = 0
var SmallBasicColorCacheFactory__sv_instance int64 = 0
func SmallBasicColorCacheFactory__sget_instance() int64 {
    SmallBasicColorCacheFactory__clinit()
    return SmallBasicColorCacheFactory__sv_instance
    return 0
}
func SmallBasicColorCacheFactory__sset_instance(v int64) int64 {
    SmallBasicColorCacheFactory__clinit()
    SmallBasicColorCacheFactory__sv_instance = v
    return v
    return 0
}
func SmallBasicColorCacheFactory__clinit() int64 {
    if (SmallBasicColorCacheFactory__sinit != 0) {
        return 0
    }
    SmallBasicColorCacheFactory__sinit = 1
    Object__clinit()
    SmallBasicColorCacheFactory__sv_instance = SmallBasicColorCacheFactory__new_0()
    return 0
    return 0
}
func SmallBasicColorCacheFactory__initFields(this int64) int64 {
    SmallBasicColorCacheFactory__uset_SIZE(this, 255)
    if (jexc != 0) {
        return 0
    }
    SmallBasicColorCacheFactory__uset_INDEX_TO_COLOR(this, jr_newArray(SmallBasicColorCacheFactory__uget_SIZE(this)))
    if (jexc != 0) {
        return 0
    }
    SmallBasicColorCacheFactory__uset_BASIC_COLOR_ARRAY(this, jr_newArray(SmallBasicColorCacheFactory__uget_SIZE(this)))
    if (jexc != 0) {
        return 0
    }
    SmallBasicColorCacheFactory__uset_colorIndex(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SmallBasicColorCacheFactory__s_getInstance_0() int64 {
    SmallBasicColorCacheFactory__clinit()
        return SmallBasicColorCacheFactory__sget_instance()
    return 0
    return 0
}
func SmallBasicColorCacheFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SmallBasicColorCacheFactory__initFields(this)
    return 0
    return 0
}
func SmallBasicColorCacheFactory__new_0() int64 {
    SmallBasicColorCacheFactory__clinit()
    var this int64 = jnew(jcid_SmallBasicColorCacheFactory, jsize_SmallBasicColorCacheFactory)
    _ = this
    SmallBasicColorCacheFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SmallBasicColorCacheFactory__m_add_1__pO(this int64, p_basicDefaultColor int64) int64 {
    var l_basicDefaultColor int64 = p_basicDefaultColor
    _ = l_basicDefaultColor
        jr_aset(SmallBasicColorCacheFactory__uget_BASIC_COLOR_ARRAY(this), SmallBasicColorCacheFactory__uget_colorIndex(this), l_basicDefaultColor)
        if (jexc != 0) {
    return 0
    }
        jr_aset(SmallBasicColorCacheFactory__uget_INDEX_TO_COLOR(this), SmallBasicColorCacheFactory__uget_colorIndex(this), jm_intValue_0(l_basicDefaultColor))
        if (jexc != 0) {
    return 0
    }
        SmallBasicColorCacheFactory__uset_colorIndex(this, ji(SmallBasicColorCacheFactory__uget_colorIndex(this) + 1))
    return 0
    return 0
}
func SmallBasicColorCacheFactory__m_getAndOrCreate_1__pI(this int64, p_colorAsInt int64) int64 {
    var l_colorAsInt int64 = p_colorAsInt
    _ = l_colorAsInt
        var l_basicColor int64 = 0
        _ = l_basicColor
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66862 bool = true
_ = jfirst_N66862
            for {
                if (!jfirst_N66862) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66862 = false
                if (!jt(jb(l_index < SmallBasicColorCacheFactory__uget_SIZE(this)))) {
                    break
                }
            if jt(jb(jr_aget(SmallBasicColorCacheFactory__uget_INDEX_TO_COLOR(this), l_index) == l_colorAsInt)) {
                return jr_aget(SmallBasicColorCacheFactory__uget_BASIC_COLOR_ARRAY(this), l_index)
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_ALPHA_MASK int64 = ji(4278190080)
        _ = l_ALPHA_MASK
        l_basicColor = jm_createInstanceAN_3__hIIS(BasicColorFactory__s_getInstance_0(), (l_colorAsInt & l_ALPHA_MASK), (l_colorAsInt & 16777215), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xBasicColor(this, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        return l_basicColor
    return 0
    return 0
}

