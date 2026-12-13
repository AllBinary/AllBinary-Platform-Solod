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
// jpackage org.allbinary.graphics.draw

// jclass DrawStringUtil extends Object
// jfield DrawStringUtil EMPTY_STRING anchor
var DrawStringUtil__sinit int64 = 0
var DrawStringUtil__sv_instance int64 = 0
func DrawStringUtil__sget_instance() int64 {
    DrawStringUtil__clinit()
    return DrawStringUtil__sv_instance
    return 0
}
func DrawStringUtil__sset_instance(v int64) int64 {
    DrawStringUtil__clinit()
    DrawStringUtil__sv_instance = v
    return v
    return 0
}
func DrawStringUtil__clinit() int64 {
    if (DrawStringUtil__sinit != 0) {
        return 0
    }
    DrawStringUtil__sinit = 1
    Object__clinit()
    DrawStringUtil__sv_instance = DrawStringUtil__new_0()
    return 0
    return 0
}
func DrawStringUtil__initFields(this int64) int64 {
    DrawStringUtil__uset_EMPTY_STRING(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    DrawStringUtil__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DrawStringUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DrawStringUtil__initFields(this)
    return 0
}
func DrawStringUtil__new_0() int64 {
    DrawStringUtil__clinit()
    var this int64 = jnew(jcid_DrawStringUtil, jsize_DrawStringUtil)
    _ = this
    DrawStringUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DrawStringUtil__s_getInstance_0() int64 {
    DrawStringUtil__clinit()
        return DrawStringUtil__sget_instance()
    return 0
    return 0
}
func DrawStringUtil__m_drawCenterString_6__pOSIIII(this int64, p_graphics int64, p_string int64, p_offset int64, p_length int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_string int64 = p_string
    _ = l_string
    var l_offset int64 = p_offset
    _ = l_offset
    var l_length int64 = p_length
    _ = l_length
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_width int64 = (jishr(jm_substringWidth_3__hSII(jm_getFont_0(l_graphics), l_string, l_offset, l_length), 1))
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        for {
            jm_drawSubstring_6__hSIIIII(l_graphics, l_string, l_offset, l_length, ji(l_x - l_width), l_y, DrawStringUtil__uget_anchor(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_1857ca841eeb, "Exception: stringLength: ")), jm_length_0(l_string)), jr_literal(&jls_1e7c211f7536, " offset: ")), l_offset), jr_literal(&jls_eaae7f069c31, " currentLength: ")), l_length)), this, jr_literal(&jls_8393fe815eea, "drawCenterString"))
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DrawStringUtil__m_drawCenterStrings_6__pOAIIII(this int64, p_graphics int64, p_stringArray int64, p_maxWidth int64, p_charHeight int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_stringArray int64 = p_stringArray
    _ = l_stringArray
    var l_maxWidth int64 = p_maxWidth
    _ = l_maxWidth
    var l_charHeight int64 = p_charHeight
    _ = l_charHeight
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_extraLines int64 = 0
        _ = l_extraLines
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69122 bool = true
_ = jfirst_N69122
            for {
                if (!jfirst_N69122) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69122 = false
                if (!jt(jb(l_index < jr_alen(l_stringArray)))) {
                    break
                }
            var l_string int64 = jr_aget(l_stringArray, l_index)
            _ = l_string
            if (jexc != 0) {
    break
    }
            if jt(jb(l_string != DrawStringUtil__uget_EMPTY_STRING(this))) {
                var l_width int64 = jm_stringWidth_1__hS(jm_getFont_0(l_graphics), l_string)
                _ = l_width
                if (jexc != 0) {
    break
    }
                var l_minTotalLines int64 = 1
                _ = l_minTotalLines
                if jt(jb(l_width > l_maxWidth)) {
                    l_minTotalLines = ji((jidiv(l_width, l_maxWidth)) + 1)
                }
                var l_linePortion int64 = jidiv(jm_length_0(l_string), l_minTotalLines)
                _ = l_linePortion
                if (jexc != 0) {
    break
    }
                var l_offset int64 = 0
                _ = l_offset
                var l_currentLength int64 = l_linePortion
                _ = l_currentLength
                var l_size int64 = jm_length_0(l_string)
                _ = l_size
                if (jexc != 0) {
    break
    }
                for jt(jb(l_offset < l_size)) {
                    if jt(jb(ji(l_offset + l_currentLength) > l_size)) {
                        l_currentLength = ji(l_size - l_offset)
                    }
                    if jt(jb(ji(l_offset + l_currentLength) != l_size)) {
                        for jt(jb(jt(jb(l_currentLength > 0)) && jt(jb(jm_charAt_1__hI(jr_aget(l_stringArray, l_index), ji(l_offset + l_currentLength)) != 32)))) {
                            l_currentLength = ji(l_currentLength - 1)
                        }
                        if (jexc != 0) {
    break
    }
                        if jt(jb(l_currentLength <= 4)) {
                            l_currentLength = l_linePortion
                        }
                    }
                    jm_drawCenterString_6__hOSIIII__xGraphics_String_int_int_int_int(this, l_graphics, l_string, l_offset, l_currentLength, l_x, ji(l_y + (ji((ji(l_index + jr_postinc(&l_extraLines))) * l_charHeight))))
                    if (jexc != 0) {
    break
    }
                    l_offset = ji(l_offset + l_currentLength)
                    l_currentLength = l_linePortion
                }
                if (jexc != 0) {
    break
    }
                l_extraLines = ji(l_extraLines - 1)
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_1857ca841eeb int64 = 0
var jls_1e7c211f7536 int64 = 0
var jls_eaae7f069c31 int64 = 0
var jls_8393fe815eea int64 = 0

