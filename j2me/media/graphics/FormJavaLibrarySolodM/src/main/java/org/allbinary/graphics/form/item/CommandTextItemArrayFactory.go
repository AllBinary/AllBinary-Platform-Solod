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
// jpackage org.allbinary.graphics.form.item

// jclass CommandTextItemArrayFactory extends Object
// jfield CommandTextItemArrayFactory list visitorInterface
var CommandTextItemArrayFactory__sinit int64 = 0
func CommandTextItemArrayFactory__clinit() int64 {
    if (CommandTextItemArrayFactory__sinit != 0) {
        return 0
    }
    CommandTextItemArrayFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CommandTextItemArrayFactory__initFields(this int64) int64 {
    CommandTextItemArrayFactory__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CommandTextItemArrayFactory__init_1(this int64, p_visitorInterface int64) int64 {
    var l_visitorInterface int64 = p_visitorInterface
    _ = l_visitorInterface
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CommandTextItemArrayFactory__initFields(this)
        CommandTextItemArrayFactory__uset_visitorInterface(this, l_visitorInterface)
    return 0
    return 0
}
func CommandTextItemArrayFactory__new_1(p_visitorInterface int64) int64 {
    CommandTextItemArrayFactory__clinit()
    var this int64 = jnew(jcid_CommandTextItemArrayFactory, jsize_CommandTextItemArrayFactory)
    _ = this
    CommandTextItemArrayFactory__init_1(this, p_visitorInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommandTextItemArrayFactory__m_getInstance_3__pOOO(this int64, p_vector int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_vector int64 = p_vector
    _ = l_vector
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        var l_vectorUtil int64 = VectorUtil__s_getInstance_0()
        _ = l_vectorUtil
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_getSize_1__hO__xAny(l_vectorUtil, l_vector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(CommandTextItemArrayFactory__uget_list(this))
        if (jexc != 0) {
    return 0
    }
        var l_textItem int64 = 0
        _ = l_textItem
        var l_priorityLimit int64 = 7
        _ = l_priorityLimit
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        var l_isLargeEnoughDisplayForBigMenu int64 = jb(jt((jb(jt(jm_isPortrait_0(l_displayInfo)) && jt(jb(jm_getLastHeight_0(l_displayInfo) >= jgetf_MEDIUM_WIDTH(ScreenInfo__s_getInstance_0())))))) || jt((jb(jt(jnot(jm_isPortrait_0(l_displayInfo))) && jt(jb(jm_getLastWidth_0(l_displayInfo) >= jgetf_MEDIUM_WIDTH(ScreenInfo__s_getInstance_0())))))))
        _ = l_isLargeEnoughDisplayForBigMenu
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jnot(l_isLargeEnoughDisplayForBigMenu)) && jt(jb(l_size > 3)))) {
            l_priorityLimit = 3
        }
        var l_command int64 = 0
        _ = l_command
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N73813 bool = true
_ = jfirst_N73813
            for {
                if (!jfirst_N73813) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N73813 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_command = jm_elementAt_2__hOI__xAny_int(l_vectorUtil, l_vector, l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getPriority_0(l_command) < l_priorityLimit)) {
                var l_aBoolean int64 = jm_visit_1__hO__xCommand(CommandTextItemArrayFactory__uget_visitorInterface(this), l_command)
                _ = l_aBoolean
                if (jexc != 0) {
    break
    }
                if jt(jm_booleanValue_0(l_aBoolean)) {
                    l_textItem = CommandTextItem__new_5(l_command, LcduiImageItem__sget_LAYOUT_DEFAULT(), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), l_backgroundBasicColor, l_foregroundBasicColor)
                    if (jexc != 0) {
    break
    }
                    jm_add_1__hO__xCommandTextItem(CommandTextItemArrayFactory__uget_list(this), l_textItem)
                    if (jexc != 0) {
    break
    }
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_textItemArray int64 = jr_newArray(jm_size_0(CommandTextItemArrayFactory__uget_list(this)))
        _ = l_textItemArray
        if (jexc != 0) {
    return 0
    }
        var l_size2 int64 = jr_alen(l_textItemArray)
        _ = l_size2
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N74348 bool = true
_ = jfirst_N74348
            for {
                if (!jfirst_N74348) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N74348 = false
                if (!jt(jb(l_index < l_size2))) {
                    break
                }
            jr_aset(l_textItemArray, l_index, jr_aget(jgetf_objectArray(CommandTextItemArrayFactory__uget_list(this)), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_textItemArray
    return 0
    return 0
}

