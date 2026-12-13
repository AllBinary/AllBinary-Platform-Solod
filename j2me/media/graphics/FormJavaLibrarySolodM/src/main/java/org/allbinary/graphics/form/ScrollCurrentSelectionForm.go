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
// jpackage org.allbinary.graphics.form

// jclass ScrollCurrentSelectionForm extends ScrollSelectionForm implements UpdateMyFontInterface
// jfield ScrollCurrentSelectionForm moveForSmallScreen updateMyFontProcessor myFontProcessor processor preItemIndexDx dx dy maxWidth
var ScrollCurrentSelectionForm__sinit int64 = 0
func ScrollCurrentSelectionForm__clinit() int64 {
    if (ScrollCurrentSelectionForm__sinit != 0) {
        return 0
    }
    ScrollCurrentSelectionForm__sinit = 1
    ScrollSelectionForm__clinit()
    return 0
    return 0
}
func ScrollCurrentSelectionForm__initFields(this int64) int64 {
    ScrollCurrentSelectionForm__uset_updateMyFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    ScrollCurrentSelectionForm__uset_myFontProcessor(this, ScrollCurrentSelectionForm__uget_updateMyFontProcessor(this))
    if (jexc != 0) {
        return 0
    }
    ScrollCurrentSelectionForm__uset_processor(this, Processor__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ScrollCurrentSelectionForm__uset_preItemIndexDx(this, ItemIndexDx__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ScrollCurrentSelectionForm__uset_maxWidth(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ScrollCurrentSelectionForm__init_8(this int64, p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_adjustedExtraBorder int64, p_moveForSmallScreen int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_title int64 = p_title
    _ = l_title
    var l_items int64 = p_items
    _ = l_items
    var l_formPaintableFactory int64 = p_formPaintableFactory
    _ = l_formPaintableFactory
    var l_border int64 = p_border
    _ = l_border
    var l_adjustedExtraBorder int64 = p_adjustedExtraBorder
    _ = l_adjustedExtraBorder
    var l_moveForSmallScreen int64 = p_moveForSmallScreen
    _ = l_moveForSmallScreen
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ScrollSelectionForm__init_7(this, l_title, l_items, l_formPaintableFactory, l_border, l_adjustedExtraBorder, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__initFields(this)
        ScrollCurrentSelectionForm__uset_moveForSmallScreen(this, l_moveForSmallScreen)
    return 0
    return 0
}
func ScrollCurrentSelectionForm__new_8(p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_adjustedExtraBorder int64, p_moveForSmallScreen int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ScrollCurrentSelectionForm__clinit()
    var this int64 = jnew(jcid_ScrollCurrentSelectionForm, jsize_ScrollCurrentSelectionForm)
    _ = this
    ScrollCurrentSelectionForm__init_8(this, p_title, p_items, p_formPaintableFactory, p_border, p_adjustedExtraBorder, p_moveForSmallScreen, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollCurrentSelectionForm__m_init_2__pOO(this int64, p_rectangle int64, p_formType int64) int64 {
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_formType int64 = p_formType
    _ = l_formType
        ScrollSelectionForm__m_init_2__hOO__xRectangle_FormType(this, l_rectangle, l_formType)
        if (jexc != 0) {
    return 0
    }
        var l_formTypeFactory int64 = FormTypeFactory__s_getInstance_0()
        _ = l_formTypeFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_formType == jgetf_TEMP_HORIZONTAL_FORM(l_formTypeFactory))) {
            ScrollCurrentSelectionForm__uset_processor(this, TempHorizontalFormProcessor__new_1(this))
            if (jexc != 0) {
    return 0
    }
            ScrollCurrentSelectionForm__uset_preItemIndexDx(this, TempHorizontalItemIndexDx__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_HORIZONTAL_FORM(l_formTypeFactory))) {
            ScrollCurrentSelectionForm__uset_processor(this, HorizontalFormProcessor__new_1(this))
            if (jexc != 0) {
    return 0
    }
            ScrollCurrentSelectionForm__uset_preItemIndexDx(this, HorizontalItemIndexDx__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_VERTICAL_CENTER_FORM(l_formTypeFactory))) {
            ScrollCurrentSelectionForm__uset_processor(this, VerticalFormProcessor__new_1(this))
            if (jexc != 0) {
    return 0
    }
            ScrollCurrentSelectionForm__uset_preItemIndexDx(this, VerticalItemIndexDx__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_NULL_FORM_TYPE(l_formTypeFactory))) {
        } else {
            jm_putF_3__hSOS(ScrollCurrentSelectionForm__uget_logUtil(this), jgetf_UNK(l_formTypeFactory), this, jgetf_INIT(ScrollCurrentSelectionForm__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
        ScrollCurrentSelectionForm__uset_myFontProcessor(this, ScrollCurrentSelectionForm__uget_updateMyFontProcessor(this))
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        ScrollCurrentSelectionForm__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_processTempHorizontalForm_0(this int64) int64 {
        ScrollCurrentSelectionForm__uset_dx(this, ji(ji(ScrollCurrentSelectionForm__uget_x(this) - 30) + (jishr(jm_getWidth_0(ScrollCurrentSelectionForm__uget_rectangle(this)), 1))))
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__uset_dy(this, ScrollCurrentSelectionForm__uget_y(this))
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_processHorizontalForm_0(this int64) int64 {
        var l_size int64 = jm_size_0(this)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_totalWidth int64 = 0
        _ = l_totalWidth
        var l_item int64 = 0
        _ = l_item
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75104 bool = true
_ = jfirst_N75104
            for {
                if (!jfirst_N75104) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75104 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_item = jm_get_1__hI(this, l_index)
            if (jexc != 0) {
    break
    }
            l_totalWidth = ji(l_totalWidth + ji(jm_getMinimumWidth_0(l_item) + ScrollCurrentSelectionForm__uget_border(this)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__uset_dx(this, ji(ji(ScrollCurrentSelectionForm__uget_x(this) + (jishr(jm_getWidth_0(ScrollCurrentSelectionForm__uget_rectangle(this)), 1))) - (jishr(l_totalWidth, 1))))
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__uset_dy(this, ji(ScrollCurrentSelectionForm__uget_y(this) + (jishr(jm_getHeight_0(ScrollCurrentSelectionForm__uget_rectangle(this)), 1))))
        if (jexc != 0) {
    return 0
    }
        if jt(ScrollCurrentSelectionForm__uget_moveForSmallScreen(this)) {
            var l_maxTitleHeight int64 = 175
            _ = l_maxTitleHeight
            if jt(jb(ScrollCurrentSelectionForm__uget_dy(this) < l_maxTitleHeight)) {
                ScrollCurrentSelectionForm__uset_dy(this, l_maxTitleHeight)
            }
        }
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_processVerticalForm_0(this int64) int64 {
        var l_totalHeight int64 = 0
        _ = l_totalHeight
        var l_size int64 = jm_size_0(this)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_item2 int64 = 0
        _ = l_item2
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75661 bool = true
_ = jfirst_N75661
            for {
                if (!jfirst_N75661) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75661 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_item2 = jm_get_1__hI(this, l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(ScrollCurrentSelectionForm__uget_maxWidth(this) < jm_getMinimumWidth_0(l_item2))) {
                ScrollCurrentSelectionForm__uset_maxWidth(this, jm_getMinimumWidth_0(l_item2))
                if (jexc != 0) {
    break
    }
            }
            l_totalHeight = ji(l_totalHeight + ji(jm_getMinimumHeight_0(l_item2) + ScrollCurrentSelectionForm__uget_border(this)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        ScrollCurrentSelectionForm__uset_dx(this, (jidiv((ji(jm_getWidth_0(ScrollCurrentSelectionForm__uget_rectangle(this)) - ScrollCurrentSelectionForm__uget_maxWidth(this))), 2)))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(this) > 0)) {
            ScrollCurrentSelectionForm__uset_dy(this, ji(ScrollCurrentSelectionForm__uget_y(this) + (jidiv((ji(jm_getHeight_0(ScrollCurrentSelectionForm__uget_rectangle(this)) - l_totalHeight)), 2))))
            if (jexc != 0) {
    return 0
    }
            if jt(ScrollCurrentSelectionForm__uget_moveForSmallScreen(this)) {
                var l_maxTitleHeight int64 = 175
                _ = l_maxTitleHeight
                if jt(jb(ScrollCurrentSelectionForm__uget_dy(this) < l_maxTitleHeight)) {
                    ScrollCurrentSelectionForm__uset_dy(this, l_maxTitleHeight)
                }
            }
        } else {
            ScrollCurrentSelectionForm__uset_dy(this, ScrollCurrentSelectionForm__uget_y(this))
        }
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_getXTempHorizontalForm_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return jm_getDiffX_1__hO__xABCustomItem(this, l_item)
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_getXHorizontalForm_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return 0
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_getXVerticalForm_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return ji(jm_getDiffX_1__hO__xABCustomItem(this, l_item) + ScrollCurrentSelectionForm__uget_halfBorder(this))
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_getDiffX_1__pO(this int64, p_item int64) int64 {
    var l_item int64 = p_item
    _ = l_item
        return (jishr((ji(ScrollCurrentSelectionForm__uget_maxWidth(this) - jm_getMinimumWidth_0(l_item))), 1))
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_getDx_0(this int64) int64 {
        return ScrollCurrentSelectionForm__uget_dx(this)
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_getDy_0(this int64) int64 {
        return ScrollCurrentSelectionForm__uget_dy(this)
    return 0
    return 0
}
func ScrollCurrentSelectionForm__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        for {
            jm_process_0(ScrollCurrentSelectionForm__uget_processor(this))
            if (jexc != 0) {
    break
    }
            var l_delta int64 = 0
            _ = l_delta
            var l_deltaX int64 = jm_getDx_0(this)
            _ = l_deltaX
            if (jexc != 0) {
    break
    }
            var l_deltaY int64 = jm_getDy_0(this)
            _ = l_deltaY
            if (jexc != 0) {
    break
    }
            var l_size int64 = jm_size_0(this)
            _ = l_size
            if (jexc != 0) {
    break
    }
            var l_formTypeFactory int64 = FormTypeFactory__s_getInstance_0()
            _ = l_formTypeFactory
            if (jexc != 0) {
    break
    }
            var l_item int64 = 0
            _ = l_item
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N77117 bool = true
_ = jfirst_N77117
                for {
                    if (!jfirst_N77117) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N77117 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_item = jm_get_1__hI(this, l_index)
                if (jexc != 0) {
    break
    }
                var l_diffX int64 = jm_getDx_4__hIOII__xint_ABCustomItem_int_int(ScrollCurrentSelectionForm__uget_preItemIndexDx(this), l_index, l_item, ScrollCurrentSelectionForm__uget_dx(this), ScrollCurrentSelectionForm__uget_dy(this))
                _ = l_diffX
                if (jexc != 0) {
    break
    }
                if jt(jb(l_index == jm_getSelectedIndex_0(this))) {
                    l_delta = jm_paintItem_5__hOIOII__xGraphics_int_ABCustomItem_int_int(this, l_graphics, l_index, l_item, ji(l_deltaX + l_diffX), l_deltaY)
                    if (jexc != 0) {
    break
    }
                    jm_paint_4__hOIII__xGraphics_int_int_int(ScrollCurrentSelectionForm__uget_paintable(this), l_graphics, l_index, ji(l_deltaX + l_diffX), l_deltaY)
                    if (jexc != 0) {
    break
    }
                } else {
                    l_delta = jm_paintUnselectedItem_5__hOIOII__xGraphics_int_ABCustomItem_int_int(this, l_graphics, l_index, l_item, ji(l_deltaX + l_diffX), l_deltaY)
                    if (jexc != 0) {
    break
    }
                    jm_paint_4__hOIII__xGraphics_int_int_int(ScrollCurrentSelectionForm__uget_paintable(this), l_graphics, l_index, ji(l_deltaX + l_diffX), l_deltaY)
                    if (jexc != 0) {
    break
    }
                }
                if jt(jb(ScrollCurrentSelectionForm__uget_formType(this) == jgetf_TEMP_HORIZONTAL_FORM(l_formTypeFactory))) {
                } else if jt(jb(ScrollCurrentSelectionForm__uget_formType(this) == jgetf_HORIZONTAL_FORM(l_formTypeFactory))) {
                    l_deltaX = l_delta
                } else if jt(jb(ScrollCurrentSelectionForm__uget_formType(this) == jgetf_VERTICAL_CENTER_FORM(l_formTypeFactory))) {
                    l_deltaY = l_delta
                } else {
                    jthrow(Exception__new_1(jgetf_UNK(l_formTypeFactory)))
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(ScrollCurrentSelectionForm__uget_logUtil(this), jgetf_EXCEPTION(ScrollCurrentSelectionForm__uget_commonStrings(this)), this, jgetf_PAINT(ScrollCurrentSelectionForm__uget_canvasStrings(this)), l_e)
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

