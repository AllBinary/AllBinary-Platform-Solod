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
// jpackage org.allbinary.media.graphics.geography.map

// jclass BasicGeographicMapCellPositionFactory extends Object
// jfield BasicGeographicMapCellPositionFactory logUtil geographicMapCellPositionArray geographicMapInterface geographicMapCellPositionFactoryInterface columns rows tiledLayer
var BasicGeographicMapCellPositionFactory__sinit int64 = 0
func BasicGeographicMapCellPositionFactory__clinit() int64 {
    if (BasicGeographicMapCellPositionFactory__sinit != 0) {
        return 0
    }
    BasicGeographicMapCellPositionFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__initFields(this int64) int64 {
    BasicGeographicMapCellPositionFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__init_1(this int64, p_geographicMapInterface int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicGeographicMapCellPositionFactory__initFields(this)
        BasicGeographicMapCellPositionFactory__uset_geographicMapInterface(this, l_geographicMapInterface)
        BasicGeographicMapCellPositionFactory__uset_geographicMapCellPositionFactoryInterface(this, jm_getGeographicMapCellPositionFactoryInterface_0(BasicGeographicMapCellPositionFactory__uget_geographicMapInterface(this)))
        if (jexc != 0) {
    return 0
    }
        BasicGeographicMapCellPositionFactory__uset_tiledLayer(this, jm_getAllBinaryTiledLayer_0(BasicGeographicMapCellPositionFactory__uget_geographicMapInterface(this)))
        if (jexc != 0) {
    return 0
    }
        BasicGeographicMapCellPositionFactory__uset_columns(this, jm_getColumns_0(BasicGeographicMapCellPositionFactory__uget_tiledLayer(this)))
        if (jexc != 0) {
    return 0
    }
        BasicGeographicMapCellPositionFactory__uset_rows(this, jm_getRows_0(BasicGeographicMapCellPositionFactory__uget_tiledLayer(this)))
        if (jexc != 0) {
    return 0
    }
        BasicGeographicMapCellPositionFactory__uset_geographicMapCellPositionArray(this, jr_newArray2(BasicGeographicMapCellPositionFactory__uget_rows(this), BasicGeographicMapCellPositionFactory__uget_columns(this)))
        if (jexc != 0) {
    return 0
    }
        jm_init_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__new_1(p_geographicMapInterface int64) int64 {
    BasicGeographicMapCellPositionFactory__clinit()
    var this int64 = jnew(jcid_BasicGeographicMapCellPositionFactory, jsize_BasicGeographicMapCellPositionFactory)
    _ = this
    BasicGeographicMapCellPositionFactory__init_1(this, p_geographicMapInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGeographicMapCellPositionFactory__m_init_0(this int64) int64 {
        var l_tiledLayer int64 = BasicGeographicMapCellPositionFactory__uget_tiledLayer(this)
        _ = l_tiledLayer
        var l_columns int64 = jm_getColumns_0(this)
        _ = l_columns
        if (jexc != 0) {
    return 0
    }
        var l_rows int64 = jm_getRows_0(this)
        _ = l_rows
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = jm_getCellWidth_0(l_tiledLayer)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getCellHeight_0(l_tiledLayer)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        {
            var l_column int64 = 0
        _ = l_column
            var jfirst_N70566 bool = true
_ = jfirst_N70566
            for {
                if (!jfirst_N70566) {
                    l_column = ji(l_column + 1)
                }
                jfirst_N70566 = false
                if (!jt(jb(l_column < l_columns))) {
                    break
                }
            {
                var l_row int64 = 0
            _ = l_row
                var jfirst_N70574 bool = true
_ = jfirst_N70574
                for {
                    if (!jfirst_N70574) {
                        l_row = ji(l_row + 1)
                    }
                    jfirst_N70574 = false
                    if (!jt(jb(l_row < l_rows))) {
                        break
                    }
                jm_createInstance_4__hIIII(this, l_column, l_row, l_width, l_height)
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
func BasicGeographicMapCellPositionFactory__m_visit_1__pO(this int64, p_geographicMapCelPositionFactoryInitVisitorInterface int64) int64 {
    var l_geographicMapCelPositionFactoryInitVisitorInterface int64 = p_geographicMapCelPositionFactoryInitVisitorInterface
    _ = l_geographicMapCelPositionFactoryInitVisitorInterface
        var l_tiledLayer int64 = BasicGeographicMapCellPositionFactory__uget_tiledLayer(this)
        _ = l_tiledLayer
        var l_columns int64 = jm_getColumns_0(this)
        _ = l_columns
        if (jexc != 0) {
    return 0
    }
        var l_rows int64 = jm_getRows_0(this)
        _ = l_rows
        if (jexc != 0) {
    return 0
    }
        for {
            var l_cellPosition int64 = 0
            _ = l_cellPosition
            {
                var l_column int64 = 0
            _ = l_column
                var jfirst_N70970 bool = true
_ = jfirst_N70970
                for {
                    if (!jfirst_N70970) {
                        l_column = ji(l_column + 1)
                    }
                    jfirst_N70970 = false
                    if (!jt(jb(l_column < l_columns))) {
                        break
                    }
                {
                    var l_row int64 = 0
                _ = l_row
                    var jfirst_N70978 bool = true
_ = jfirst_N70978
                    for {
                        if (!jfirst_N70978) {
                            l_row = ji(l_row + 1)
                        }
                        jfirst_N70978 = false
                        if (!jt(jb(l_row < l_rows))) {
                            break
                        }
                    l_cellPosition = jm_getAt_2__hII(this, l_column, l_row)
                    if (jexc != 0) {
    break
    }
                    jm_visit_2__hOO__xAllBinaryTiledLayer_GeographicMapCellPosition(l_geographicMapCelPositionFactoryInitVisitorInterface, l_tiledLayer, l_cellPosition)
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
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonSeps int64 = CommonSeps__s_getInstance_0()
            _ = l_commonSeps
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(BasicGeographicMapCellPositionFactory__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_BRACKET_OPEN(l_commonSeps)), l_rows), jgetf_BRACKET_CLOSE(l_commonSeps)), jgetf_BRACKET_OPEN(l_commonSeps)), l_columns), jgetf_BRACKET_CLOSE(l_commonSeps))), this, jr_literal(&jls_a03dc981f84f, "visit"), l_e)
            if (jexc != 0) {
    return 0
    }
            jthrow(l_e)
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
func BasicGeographicMapCellPositionFactory__m_getAt_2__pII(this int64, p_i_column int64, p_i_row int64) int64 {
    var l_i_column int64 = p_i_column
    _ = l_i_column
    var l_i_row int64 = p_i_row
    _ = l_i_row
        return jr_aget(jr_aget(BasicGeographicMapCellPositionFactory__uget_geographicMapCellPositionArray(this), l_i_row), l_i_column)
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__m_getInstance_1__pO(this int64, p_anotherMapGeographicMapCellPosition int64) int64 {
    var l_anotherMapGeographicMapCellPosition int64 = p_anotherMapGeographicMapCellPosition
    _ = l_anotherMapGeographicMapCellPosition
        return jm_getAt_2__hII(this, jm_getColumn_0(l_anotherMapGeographicMapCellPosition), jm_getRow_0(l_anotherMapGeographicMapCellPosition))
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__m_createInstance_4__pIIII(this int64, p_i_column int64, p_i_row int64, p_width int64, p_height int64) int64 {
    var l_i_column int64 = p_i_column
    _ = l_i_column
    var l_i_row int64 = p_i_row
    _ = l_i_row
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_cellPositionCanBeNull int64 = jr_aget(jr_aget(BasicGeographicMapCellPositionFactory__uget_geographicMapCellPositionArray(this), l_i_row), l_i_column)
        _ = l_cellPositionCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_cellPositionCanBeNull == 0)) {
            l_cellPositionCanBeNull = jm_getInstance_7__hOIIIIII(BasicGeographicMapCellPositionFactory__uget_geographicMapCellPositionFactoryInterface(this), BasicGeographicMapCellPositionFactory__uget_geographicMapInterface(this), l_i_column, l_i_row, BasicGeographicMapCellPositionFactory__uget_columns(this), BasicGeographicMapCellPositionFactory__uget_rows(this), l_width, l_height)
            if (jexc != 0) {
    return 0
    }
            jr_aset(jr_aget(BasicGeographicMapCellPositionFactory__uget_geographicMapCellPositionArray(this), l_i_row), l_i_column, l_cellPositionCanBeNull)
            if (jexc != 0) {
    return 0
    }
        }
        return l_cellPositionCanBeNull
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__m_getColumns_0(this int64) int64 {
        return BasicGeographicMapCellPositionFactory__uget_columns(this)
    return 0
    return 0
}
func BasicGeographicMapCellPositionFactory__m_getRows_0(this int64) int64 {
        return BasicGeographicMapCellPositionFactory__uget_rows(this)
    return 0
    return 0
}
var jls_a03dc981f84f int64 = 0

