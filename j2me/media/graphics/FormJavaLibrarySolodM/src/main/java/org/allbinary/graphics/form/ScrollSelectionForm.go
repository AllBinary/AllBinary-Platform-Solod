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

// jclass ScrollSelectionForm extends PaintableForm
// jfield ScrollSelectionForm rectangleCollisionUtil border halfBorder buttonBasicColor scrollSelectionFormFormTypeItemIndexPaintable formTypeItemIndexDx paintable adjustedExtraBorder
var ScrollSelectionForm__sinit int64 = 0
var ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_FORM int64 = 0
func ScrollSelectionForm__sget_NULL_SCROLL_SELECTION_FORM() int64 {
    ScrollSelectionForm__clinit()
    return ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_FORM
    return 0
}
func ScrollSelectionForm__sset_NULL_SCROLL_SELECTION_FORM(v int64) int64 {
    ScrollSelectionForm__clinit()
    ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_FORM = v
    return v
    return 0
}
var ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_HORIZONTAL_FORM int64 = 0
func ScrollSelectionForm__sget_NULL_SCROLL_SELECTION_HORIZONTAL_FORM() int64 {
    ScrollSelectionForm__clinit()
    return ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_HORIZONTAL_FORM
    return 0
}
func ScrollSelectionForm__sset_NULL_SCROLL_SELECTION_HORIZONTAL_FORM(v int64) int64 {
    ScrollSelectionForm__clinit()
    ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_HORIZONTAL_FORM = v
    return v
    return 0
}
var ScrollSelectionForm__sv_INSIDE_FORM int64 = 0
func ScrollSelectionForm__sget_INSIDE_FORM() int64 {
    ScrollSelectionForm__clinit()
    return ScrollSelectionForm__sv_INSIDE_FORM
    return 0
}
func ScrollSelectionForm__sset_INSIDE_FORM(v int64) int64 {
    ScrollSelectionForm__clinit()
    ScrollSelectionForm__sv_INSIDE_FORM = v
    return v
    return 0
}
var ScrollSelectionForm__sv_IS_IN_FORM int64 = 0
func ScrollSelectionForm__sget_IS_IN_FORM() int64 {
    ScrollSelectionForm__clinit()
    return ScrollSelectionForm__sv_IS_IN_FORM
    return 0
}
func ScrollSelectionForm__sset_IS_IN_FORM(v int64) int64 {
    ScrollSelectionForm__clinit()
    ScrollSelectionForm__sv_IS_IN_FORM = v
    return v
    return 0
}
var ScrollSelectionForm__sv_GET_SELECTED_INDEX int64 = 0
func ScrollSelectionForm__sget_GET_SELECTED_INDEX() int64 {
    ScrollSelectionForm__clinit()
    return ScrollSelectionForm__sv_GET_SELECTED_INDEX
    return 0
}
func ScrollSelectionForm__sset_GET_SELECTED_INDEX(v int64) int64 {
    ScrollSelectionForm__clinit()
    ScrollSelectionForm__sv_GET_SELECTED_INDEX = v
    return v
    return 0
}
func ScrollSelectionForm__clinit() int64 {
    if (ScrollSelectionForm__sinit != 0) {
        return 0
    }
    ScrollSelectionForm__sinit = 1
    PaintableForm__clinit()
    ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_FORM = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    ScrollSelectionForm__sv_NULL_SCROLL_SELECTION_HORIZONTAL_FORM = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    ScrollSelectionForm__sv_INSIDE_FORM = jr_literal(&jls_3ee30841e523, " inside form")
    ScrollSelectionForm__sv_IS_IN_FORM = jr_literal(&jls_65349bfcc881, "isInForm")
    ScrollSelectionForm__sv_GET_SELECTED_INDEX = jr_literal(&jls_b753e2ee63e7, "getSelectedIndexForPoint")
    return 0
    return 0
}
func ScrollSelectionForm__initFields(this int64) int64 {
    ScrollSelectionForm__uset_rectangleCollisionUtil(this, RectangleCollisionUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ScrollSelectionForm__uset_scrollSelectionFormFormTypeItemIndexPaintable(this, ItemIndexPaintable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ScrollSelectionForm__uset_formTypeItemIndexDx(this, ItemIndexDx__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ScrollSelectionForm__uset_paintable(this, ItemPaintableFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ScrollSelectionForm__s_createForm_6__pSAOIOO(p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ScrollSelectionForm__clinit()
    var l_title int64 = p_title
    _ = l_title
    var l_items int64 = p_items
    _ = l_items
    var l_formPaintableFactory int64 = p_formPaintableFactory
    _ = l_formPaintableFactory
    var l_border int64 = p_border
    _ = l_border
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        for {
            if jt(jb(l_formPaintableFactory == ItemPaintableFactory__s_getInstance_0())) {
                return ScrollSelectionForm__new_7(l_title, l_items, l_formPaintableFactory, l_border, (-3), l_backgroundBasicColor, l_foregroundBasicColor)
            } else {
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    break
    }
                var l_logUtil int64 = LogUtil__s_getInstance_0()
                _ = l_logUtil
                if (jexc != 0) {
    break
    }
                jm_putF_3__hSOS__xString_LogUtil_String(l_logUtil, jgetf_EXCEPTION(l_commonStrings), l_logUtil, jgetf_EXCEPTION(l_commonStrings))
                if (jexc != 0) {
    break
    }
                return PaintableForm__s_getNullPaintableForm_0()
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            var l_logUtil int64 = LogUtil__s_getInstance_0()
            _ = l_logUtil
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), l_logUtil, jgetf_EXCEPTION(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            return PaintableForm__s_getNullPaintableForm_0()
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollSelectionForm__s_getNullScrollSelectionForm_0() int64 {
    ScrollSelectionForm__clinit()
        if jt(jb(ScrollSelectionForm__sget_NULL_SCROLL_SELECTION_FORM() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            ScrollSelectionForm__sset_NULL_SCROLL_SELECTION_FORM(ScrollSelectionForm__s_createForm_6__hSAUIUU(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jr_newArray(0), ItemPaintableFactory__s_getInstance_0(), 0, jgetf_BLACK(BasicColorFactory__s_getInstance_0()), jgetf_WHITE(BasicColorFactory__s_getInstance_0())))
            if (jexc != 0) {
    return 0
    }
        }
        return ScrollSelectionForm__sget_NULL_SCROLL_SELECTION_FORM()
    return 0
    return 0
}
func ScrollSelectionForm__s_getNullScrollSelectionFormHorizontal_0() int64 {
    ScrollSelectionForm__clinit()
        if jt(jb(ScrollSelectionForm__sget_NULL_SCROLL_SELECTION_HORIZONTAL_FORM() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            ScrollSelectionForm__sset_NULL_SCROLL_SELECTION_HORIZONTAL_FORM(ScrollSelectionForm__s_createForm_6__hSAUIUU(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jr_newArray(0), ItemPaintableFactory__s_getInstance_0(), 0, jgetf_BLACK(BasicColorFactory__s_getInstance_0()), jgetf_WHITE(BasicColorFactory__s_getInstance_0())))
            if (jexc != 0) {
    return 0
    }
        }
        return ScrollSelectionForm__sget_NULL_SCROLL_SELECTION_HORIZONTAL_FORM()
    return 0
    return 0
}
func ScrollSelectionForm__init_7(this int64, p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_adjustedExtraBorder int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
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
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        PaintableForm__init_4(this, l_title, l_items, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        ScrollSelectionForm__initFields(this)
        ScrollSelectionForm__uset_adjustedExtraBorder(this, l_adjustedExtraBorder)
        ScrollSelectionForm__uset_buttonBasicColor(this, l_foregroundBasicColor)
        ScrollSelectionForm__uset_border(this, l_border)
        ScrollSelectionForm__uset_halfBorder(this, (jishr(l_border, 1)))
        ScrollSelectionForm__uset_paintable(this, jm_getInstanceItemPaintable_1__hO(l_formPaintableFactory, this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ScrollSelectionForm__new_7(p_title int64, p_items int64, p_formPaintableFactory int64, p_border int64, p_adjustedExtraBorder int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ScrollSelectionForm__clinit()
    var this int64 = jnew(jcid_ScrollSelectionForm, jsize_ScrollSelectionForm)
    _ = this
    ScrollSelectionForm__init_7(this, p_title, p_items, p_formPaintableFactory, p_border, p_adjustedExtraBorder, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollSelectionForm__m_init_2__pOO(this int64, p_rectangle int64, p_formType int64) int64 {
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_formType int64 = p_formType
    _ = l_formType
        PaintableForm__m_init_2__hOO__xRectangle_FormType(this, l_rectangle, l_formType)
        if (jexc != 0) {
    return 0
    }
        var l_formTypeFactory int64 = FormTypeFactory__s_getInstance_0()
        _ = l_formTypeFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_formType == jgetf_HORIZONTAL_FORM(l_formTypeFactory))) {
            ScrollSelectionForm__uset_scrollSelectionFormFormTypeItemIndexPaintable(this, ScrollSelectionFormHorizontalPaintable__new_1(this))
            if (jexc != 0) {
    return 0
    }
            ScrollSelectionForm__uset_formTypeItemIndexDx(this, ScrollSelectionFormHorizontalDx__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_VERTICAL_CENTER_FORM(l_formTypeFactory))) {
            ScrollSelectionForm__uset_scrollSelectionFormFormTypeItemIndexPaintable(this, ScrollSelectionFormVerticalPaintable__new_1(this))
            if (jexc != 0) {
    return 0
    }
            ScrollSelectionForm__uset_formTypeItemIndexDx(this, ScrollSelectionFormVericalDx__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_TEMP_HORIZONTAL_FORM(l_formTypeFactory))) {
            ScrollSelectionForm__uset_scrollSelectionFormFormTypeItemIndexPaintable(this, ScrollSelectionFormTempHorizontalPaintable__new_1(this))
            if (jexc != 0) {
    return 0
    }
            ScrollSelectionForm__uset_formTypeItemIndexDx(this, ScrollSelectionFormTempHorizontalDx__new_1(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_formType == jgetf_NULL_FORM_TYPE(l_formTypeFactory))) {
        } else {
            jthrow(Exception__new_1(jgetf_UNK(l_formTypeFactory)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ScrollSelectionForm__m_paintItemHorizontal_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_width int64 = jm_getMinimumWidth_0(l_item)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        return ji(ji(l_x + l_width) + ScrollSelectionForm__uget_border(this))
    return 0
    return 0
}
func ScrollSelectionForm__m_paintItemVertical_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_height int64 = jm_getMinimumHeight_0(l_item)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        return ji(ji(l_y + l_height) + ScrollSelectionForm__uget_border(this))
    return 0
    return 0
}
func ScrollSelectionForm__m_paintItemTempHorizontal_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        return 0
    return 0
    return 0
}
func ScrollSelectionForm__m_getSelectedIndexForPointHorizontalDx_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return ji(l_dx - ScrollSelectionForm__uget_halfBorder(this))
    return 0
    return 0
}
func ScrollSelectionForm__m_getSelectedIndexForPointVerticalDx_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return ji(l_dx + jm_getDiffX_1__hO__xABCustomItem(this, l_item))
    return 0
    return 0
}
func ScrollSelectionForm__m_getSelectedIndexForPointTempHorizontalDx_4__pIOII(this int64, p_index int64, p_item int64, p_dx int64, p_dy int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        return ji(l_dx + jm_getDiffX_1__hO__xABCustomItem(this, l_item))
    return 0
    return 0
}
func ScrollSelectionForm__m_append_1__pO(this int64, p_item int64) int64 {
    var l_item int64 = p_item
    _ = l_item
        return PaintableForm__m_append_1__hO__xABCustomItem(this, l_item)
    return 0
    return 0
}
func ScrollSelectionForm__m_getSelectedItem_1__pO(this int64, p_point int64) int64 {
    var l_point int64 = p_point
    _ = l_point
        var l_index int64 = jm_getSelectedIndexForPoint_1__hO__xGPoint(this, l_point)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index != (-1))) {
            return jm_get_1__hI(this, l_index)
        } else {
            return ABCustomItem__s_getNullInstance_0()
        }
    return 0
    return 0
}
func ScrollSelectionForm__m_getItemIndex_1__pO(this int64, p_item int64) int64 {
    var l_item int64 = p_item
    _ = l_item
        var l_nextItem int64 = 0
        _ = l_nextItem
        var l_size int64 = jm_size_0(this)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N84409 bool = true
_ = jfirst_N84409
            for {
                if (!jfirst_N84409) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N84409 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_nextItem = jm_get_1__hI(this, l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_nextItem == l_item)) {
                return l_index
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return (-1)
    return 0
    return 0
}
func ScrollSelectionForm__m_getStartIndex_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func ScrollSelectionForm__m_getSelectedIndexForPoint_1__pO(this int64, p_point int64) int64 {
    var l_point int64 = p_point
    _ = l_point
        var l_start int64 = jm_getStartIndex_0(this)
        _ = l_start
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(this)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_dx int64 = jm_getDx_0(this)
        _ = l_dx
        if (jexc != 0) {
    return 0
    }
        var l_dy int64 = jm_getDy_0(this)
        _ = l_dy
        if (jexc != 0) {
    return 0
    }
        var l_formTypeFactory int64 = FormTypeFactory__s_getInstance_0()
        _ = l_formTypeFactory
        if (jexc != 0) {
    return 0
    }
        var l_commonLabels int64 = CommonLabels__s_getInstance_0()
        _ = l_commonLabels
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_START_LABEL(l_commonLabels))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_start)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_TOTAL_LABEL(l_commonLabels))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_size)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(ScrollSelectionForm__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, ScrollSelectionForm__sget_GET_SELECTED_INDEX())
        if (jexc != 0) {
    return 0
    }
        var l_item int64 = 0
        _ = l_item
        var l_width int64 = 0
        _ = l_width
        var l_height int64 = 0
        _ = l_height
        var l_diffX int64 = 0
        _ = l_diffX
        {
            var l_index int64 = l_start
        _ = l_index
            var jfirst_N85371 bool = true
_ = jfirst_N85371
            for {
                if (!jfirst_N85371) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N85371 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_item = jm_get_1__hI(this, l_index)
            if (jexc != 0) {
    break
    }
            l_width = jm_getMinimumWidth_0(l_item)
            if (jexc != 0) {
    break
    }
            l_height = jm_getMinimumHeight_0(l_item)
            if (jexc != 0) {
    break
    }
            l_diffX = jm_getDx_4__hIOII__xint_ABCustomItem_int_int(ScrollSelectionForm__uget_formTypeItemIndexDx(this), l_index, l_item, l_dx, l_dy)
            if (jexc != 0) {
    break
    }
            if jt(jm_isInside_6__hIIIIII(ScrollSelectionForm__uget_rectangleCollisionUtil(this), l_diffX, ji(l_dy - ScrollSelectionForm__uget_halfBorder(this)), ji(ji(l_diffX + l_width) + ScrollSelectionForm__uget_border(this)), ji(ji(ji(l_dy + l_height) + ScrollSelectionForm__uget_halfBorder(this)) + 1), jm_getX_0(l_point), jm_getY_0(l_point))) {
                jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_ITEM_LABEL(l_commonLabels))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jm_getLabel_0(l_item))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_INDEX_LABEL(l_commonLabels))
                if (jexc != 0) {
    break
    }
                jm_appendint_1__hI(l_stringBuffer, l_index)
                if (jexc != 0) {
    break
    }
                jm_putF_3__hSOS(ScrollSelectionForm__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, ScrollSelectionForm__sget_GET_SELECTED_INDEX())
                if (jexc != 0) {
    break
    }
                return l_index
            }
            if jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_HORIZONTAL_FORM(l_formTypeFactory))) {
                l_dx = ji(ji(l_dx + l_width) + ScrollSelectionForm__uget_border(this))
                if jt(jb(l_dx > jm_getMaxX_0(ScrollSelectionForm__uget_rectangle(this)))) {
                    break
                }
            } else if jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_VERTICAL_CENTER_FORM(l_formTypeFactory))) {
                l_dy = ji(ji(l_dy + l_height) + ScrollSelectionForm__uget_border(this))
                if jt(jb(l_dy > jm_getMaxY_0(ScrollSelectionForm__uget_rectangle(this)))) {
                    break
                }
            } else if jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_NULL_FORM_TYPE(l_formTypeFactory))) {
            } else {
                jthrow(Exception__new_1(jgetf_UNK(l_formTypeFactory)))
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return (-1)
    return 0
    return 0
}
func ScrollSelectionForm__m_processInputKey_1__pI(this int64, p_gameKeyCode int64) int64 {
    var l_gameKeyCode int64 = p_gameKeyCode
    _ = l_gameKeyCode
        var l_formTypeFactory int64 = FormTypeFactory__s_getInstance_0()
        _ = l_formTypeFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(this) == 0)) {
            return (-1)
        }
        var l_index int64 = jm_getSelectedIndex_0(this)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_HORIZONTAL_FORM(l_formTypeFactory))) || jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_TEMP_HORIZONTAL_FORM(l_formTypeFactory))))) {
            if jt(jb(l_gameKeyCode == Canvas__sget_RIGHT())) {
                l_index = ji(l_index + 1)
            } else if jt(jb(l_gameKeyCode == Canvas__sget_LEFT())) {
                l_index = ji(l_index - 1)
            }
        } else if jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_VERTICAL_CENTER_FORM(l_formTypeFactory))) {
            if jt(jb(l_gameKeyCode == Canvas__sget_DOWN())) {
                l_index = ji(l_index + 1)
            } else if jt(jb(l_gameKeyCode == Canvas__sget_UP())) {
                l_index = ji(l_index - 1)
            }
        } else if jt(jb(ScrollSelectionForm__uget_formType(this) == jgetf_NULL_FORM_TYPE(l_formTypeFactory))) {
        } else {
            jthrow(Exception__new_1(jgetf_UNK(l_formTypeFactory)))
            if (jexc != 0) {
    return 0
    }
        }
        var l_max int64 = ji(jm_size_0(this) - 1)
        _ = l_max
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index < 0)) {
            jm_setSelectedIndex_1__hI(this, 0)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_index > l_max)) {
            jm_setSelectedIndex_1__hI(this, l_max)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setSelectedIndex_1__hI(this, l_index)
            if (jexc != 0) {
    return 0
    }
        }
        return (-1)
    return 0
    return 0
}
func ScrollSelectionForm__m_isInForm_1__pO(this int64, p_point int64) int64 {
    var l_point int64 = p_point
    _ = l_point
        if jt(jm_isInside_6__hUUIIII(ScrollSelectionForm__uget_rectangleCollisionUtil(this), ScrollSelectionForm__uget_x(this), ji(ScrollSelectionForm__uget_y(this) - ScrollSelectionForm__uget_halfBorder(this)), ji(jm_getMaxX_0(ScrollSelectionForm__uget_rectangle(this)) + ScrollSelectionForm__uget_border(this)), ji(jm_getMaxY_0(ScrollSelectionForm__uget_rectangle(this)) + ScrollSelectionForm__uget_border(this)), jm_getX_0(l_point), jm_getY_0(l_point))) {
            jm_putF_3__hSOS(ScrollSelectionForm__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_toString_1__hO__xGPoint(StringUtil__s_getInstance_0(), l_point)), ScrollSelectionForm__sget_INSIDE_FORM())), this, ScrollSelectionForm__sget_IS_IN_FORM())
            if (jexc != 0) {
    return 0
    }
            return 1
        }
        return 0
    return 0
    return 0
}
func ScrollSelectionForm__m_paintItem_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(l_item, l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = jm_getMinimumWidth_0(l_item)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getMinimumHeight_0(l_item)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hI(l_graphics, jm_intValue_0(jm_getButtonBasicColor_0(this)))
        if (jexc != 0) {
    return 0
    }
        var l_adjustedBorder int64 = 3
        _ = l_adjustedBorder
        jm_drawRect_4__hIIII(l_graphics, ji(ji(l_x - ScrollSelectionForm__uget_halfBorder(this)) - l_adjustedBorder), ji(ji(l_y - ScrollSelectionForm__uget_halfBorder(this)) - l_adjustedBorder), ji(ji(l_width + ScrollSelectionForm__uget_border(this)) + ScrollSelectionForm__uget_adjustedExtraBorder(this)), ji(ji(l_height + ScrollSelectionForm__uget_border(this)) + ScrollSelectionForm__uget_adjustedExtraBorder(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_paint_5__hOIOII__xGraphics_int_ABCustomItem_int_int(ScrollSelectionForm__uget_scrollSelectionFormFormTypeItemIndexPaintable(this), l_graphics, l_index, l_item, l_x, l_y)
    return 0
    return 0
}
func ScrollSelectionForm__m_paintUnselectedItem_5__pOIOII(this int64, p_graphics int64, p_index int64, p_item int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_index int64 = p_index
    _ = l_index
    var l_item int64 = p_item
    _ = l_item
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setColor_1__hI(l_graphics, jm_intValue_0(jm_getButtonBasicColor_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_paintUnselected_3__hOII__xGraphics_int_int(l_item, l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        return jm_paint_5__hOIOII__xGraphics_int_ABCustomItem_int_int(ScrollSelectionForm__uget_scrollSelectionFormFormTypeItemIndexPaintable(this), l_graphics, l_index, l_item, l_x, l_y)
    return 0
    return 0
}
func ScrollSelectionForm__m_getDiffX_1__pO(this int64, p_item int64) int64 {
    var l_item int64 = p_item
    _ = l_item
        return 0
    return 0
    return 0
}
func ScrollSelectionForm__m_getDx_0(this int64) int64 {
        return ScrollSelectionForm__uget_x(this)
    return 0
    return 0
}
func ScrollSelectionForm__m_getDy_0(this int64) int64 {
        return ScrollSelectionForm__uget_y(this)
    return 0
    return 0
}
func ScrollSelectionForm__m_setButtonBasicColor_1__pO(this int64, p_buttonBasicColor int64) int64 {
    var l_buttonBasicColor int64 = p_buttonBasicColor
    _ = l_buttonBasicColor
        ScrollSelectionForm__uset_buttonBasicColor(this, l_buttonBasicColor)
    return 0
    return 0
}
func ScrollSelectionForm__m_getButtonBasicColor_0(this int64) int64 {
        return ScrollSelectionForm__uget_buttonBasicColor(this)
    return 0
    return 0
}
var jls_3ee30841e523 int64 = 0
var jls_65349bfcc881 int64 = 0
var jls_b753e2ee63e7 int64 = 0

