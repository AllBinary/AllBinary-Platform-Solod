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
// jpackage org.allbinary.graphics

// jclass CellPositionFactory extends Object
// jfield CellPositionFactory logUtil NONE cellPositionArray columns rows
var CellPositionFactory__sinit int64 = 0
var CellPositionFactory__sv_SINGLETON int64 = 0
func CellPositionFactory__sget_SINGLETON() int64 {
    CellPositionFactory__clinit()
    return CellPositionFactory__sv_SINGLETON
    return 0
}
func CellPositionFactory__sset_SINGLETON(v int64) int64 {
    CellPositionFactory__clinit()
    CellPositionFactory__sv_SINGLETON = v
    return v
    return 0
}
func CellPositionFactory__clinit() int64 {
    if (CellPositionFactory__sinit != 0) {
        return 0
    }
    CellPositionFactory__sinit = 1
    Object__clinit()
    CellPositionFactory__sv_SINGLETON = CellPositionFactory__new_0()
    return 0
    return 0
}
func CellPositionFactory__initFields(this int64) int64 {
    CellPositionFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CellPositionFactory__uset_NONE(this, CellPosition__new_4((-1), (-1), (-1), (-1)))
    if (jexc != 0) {
        return 0
    }
    CellPositionFactory__uset_cellPositionArray(this, jr_newArray2(0, 0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CellPositionFactory__s_getInstance_0() int64 {
    CellPositionFactory__clinit()
        return CellPositionFactory__sget_SINGLETON()
    return 0
    return 0
}
func CellPositionFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CellPositionFactory__initFields(this)
    return 0
    return 0
}
func CellPositionFactory__new_0() int64 {
    CellPositionFactory__clinit()
    var this int64 = jnew(jcid_CellPositionFactory, jsize_CellPositionFactory)
    _ = this
    CellPositionFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CellPositionFactory__m_init_2__pII(this int64, p_columns int64, p_rows int64) int64 {
    var l_columns int64 = p_columns
    _ = l_columns
    var l_rows int64 = p_rows
    _ = l_rows
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1f3b4eedb125, "Init: columns: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_columns)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8213a01fbb1c, " rows: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_rows)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(CellPositionFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_INIT(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        CellPositionFactory__uset_cellPositionArray(this, jr_newArray2(l_columns, l_rows))
        if (jexc != 0) {
    return 0
    }
        CellPositionFactory__uset_columns(this, l_columns)
        CellPositionFactory__uset_rows(this, l_rows)
        {
            var l_column int64 = 0
        _ = l_column
            var jfirst_N68153 bool = true
_ = jfirst_N68153
            for {
                if (!jfirst_N68153) {
                    l_column = ji(l_column + 1)
                }
                jfirst_N68153 = false
                if (!jt(jb(l_column < l_columns))) {
                    break
                }
            {
                var l_row int64 = 0
            _ = l_row
                var jfirst_N68161 bool = true
_ = jfirst_N68161
                for {
                    if (!jfirst_N68161) {
                        l_row = ji(l_row + 1)
                    }
                    jfirst_N68161 = false
                    if (!jt(jb(l_row < l_rows))) {
                        break
                    }
                jm_createInstance_2__hII(this, l_column, l_row)
                if (jexc != 0) {
    break
    }
                }
            }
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
func CellPositionFactory__m_getInstanceColRow_2__pII(this int64, p_i_column int64, p_i_row int64) int64 {
    var l_i_column int64 = p_i_column
    _ = l_i_column
    var l_i_row int64 = p_i_row
    _ = l_i_row
        for {
            return jr_aget(jr_aget(CellPositionFactory__uget_cellPositionArray(this), l_i_column), l_i_row)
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
            jm_put_4__hSOSU(CellPositionFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_76c77b250d76, "columns: ")), jm_getColumns_0(this)), jr_literal(&jls_8213a01fbb1c, " rows: ")), jm_getRows_0(this)), jr_literal(&jls_44ecfb28d08e, " col: ")), l_i_column), jr_literal(&jls_c758e483d7ad, " row: ")), l_i_row)), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            return CellPositionFactory__uget_NONE(this)
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CellPositionFactory__m_createInstance_2__pII(this int64, p_i_column int64, p_i_row int64) int64 {
    var l_i_column int64 = p_i_column
    _ = l_i_column
    var l_i_row int64 = p_i_row
    _ = l_i_row
        var l_cellPositionCanBeNull int64 = jr_aget(jr_aget(CellPositionFactory__uget_cellPositionArray(this), l_i_column), l_i_row)
        _ = l_cellPositionCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_cellPositionCanBeNull == 0)) {
            l_cellPositionCanBeNull = CellPosition__new_4(l_i_column, l_i_row, CellPositionFactory__uget_columns(this), CellPositionFactory__uget_rows(this))
            if (jexc != 0) {
    return 0
    }
            jr_aset(jr_aget(CellPositionFactory__uget_cellPositionArray(this), l_i_column), l_i_row, l_cellPositionCanBeNull)
            if (jexc != 0) {
    return 0
    }
        }
        return l_cellPositionCanBeNull
    return 0
    return 0
}
func CellPositionFactory__m_getColumns_0(this int64) int64 {
        return CellPositionFactory__uget_columns(this)
    return 0
    return 0
}
func CellPositionFactory__m_getRows_0(this int64) int64 {
        return CellPositionFactory__uget_rows(this)
    return 0
    return 0
}
var jls_1f3b4eedb125 int64 = 0
var jls_8213a01fbb1c int64 = 0
var jls_76c77b250d76 int64 = 0
var jls_44ecfb28d08e int64 = 0
var jls_c758e483d7ad int64 = 0

