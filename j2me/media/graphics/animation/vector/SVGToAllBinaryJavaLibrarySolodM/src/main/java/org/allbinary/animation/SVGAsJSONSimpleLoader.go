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
// jpackage org.allbinary.animation

// jclass SVGAsJSONSimpleLoader extends Object
// jfield SVGAsJSONSimpleLoader graphicsStrings shapeTypeFactory KEY_SVG KEY_X1 KEY_Y1 KEY_X2 KEY_Y2 KEY_CX KEY_CY KEY_R KEY_X KEY_Y ERROR_PARSE_SVG_JSON ERROR_MISSING_KEY_PREFIX ERROR_INVALID_NUMBER_PREFIX ERROR_EXPECTED_OBJECT_PREFIX EMPTY_POINTS SHAPE_SEPARATOR CIRCLE_SEGMENTS
var SVGAsJSONSimpleLoader__sinit int64 = 0
var SVGAsJSONSimpleLoader__sv_instance int64 = 0
func SVGAsJSONSimpleLoader__sget_instance() int64 {
    SVGAsJSONSimpleLoader__clinit()
    return SVGAsJSONSimpleLoader__sv_instance
    return 0
}
func SVGAsJSONSimpleLoader__sset_instance(v int64) int64 {
    SVGAsJSONSimpleLoader__clinit()
    SVGAsJSONSimpleLoader__sv_instance = v
    return v
    return 0
}
func SVGAsJSONSimpleLoader__clinit() int64 {
    if (SVGAsJSONSimpleLoader__sinit != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__sinit = 1
    Object__clinit()
    SVGAsJSONSimpleLoader__sv_instance = SVGAsJSONSimpleLoader__new_0()
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__initFields(this int64) int64 {
    SVGAsJSONSimpleLoader__uset_graphicsStrings(this, GraphicsStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_shapeTypeFactory(this, ShapeTypeFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_SVG(this, jr_literal(&jls_c1903d6ec375, "svg"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_X1(this, jr_literal(&jls_3ddda0baf568, "x1"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_Y1(this, jr_literal(&jls_9113f9661251, "y1"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_X2(this, jr_literal(&jls_af37caf2133f, "x2"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_Y2(this, jr_literal(&jls_89877d030c29, "y2"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_CX(this, jr_literal(&jls_6d50de580a7a, "cx"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_CY(this, jr_literal(&jls_3d8dc008ab13, "cy"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_R(this, jr_literal(&jls_59e6c6fecfab, "r"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_X(this, jgetf_X(PositionStrings__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_KEY_Y(this, jgetf_Y(PositionStrings__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_ERROR_PARSE_SVG_JSON(this, jr_literal(&jls_b9114db346a8, "Unable to parse SVG JSON"))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_ERROR_MISSING_KEY_PREFIX(this, jr_literal(&jls_db943efe512e, "Missing key: "))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_ERROR_INVALID_NUMBER_PREFIX(this, jr_literal(&jls_5e89f7610fb9, "Invalid number for key: "))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_ERROR_EXPECTED_OBJECT_PREFIX(this, jr_literal(&jls_1a9405a41578, "Expected object for: "))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_EMPTY_POINTS(this, PrimitiveIntUtil__s_getTwoDimensionalArrayInstance_0())
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_SHAPE_SEPARATOR(this, jr_aput(jr_aput(jr_newArray(2), 0, 1000), 1, 1000))
    if (jexc != 0) {
        return 0
    }
    SVGAsJSONSimpleLoader__uset_CIRCLE_SEGMENTS(this, 16)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SVGAsJSONSimpleLoader__initFields(this)
    return 0
}
func SVGAsJSONSimpleLoader__new_0() int64 {
    SVGAsJSONSimpleLoader__clinit()
    var this int64 = jnew(jcid_SVGAsJSONSimpleLoader, jsize_SVGAsJSONSimpleLoader)
    _ = this
    SVGAsJSONSimpleLoader__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SVGAsJSONSimpleLoader__s_getInstance_0() int64 {
    SVGAsJSONSimpleLoader__clinit()
        return SVGAsJSONSimpleLoader__sget_instance()
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_load_1__pS(this int64, p_svgAsJson int64) int64 {
    var l_svgAsJson int64 = p_svgAsJson
    _ = l_svgAsJson
        if jt(jb(l_svgAsJson == 0)) {
            return SVGAsJSONSimpleLoader__uget_EMPTY_POINTS(this)
        }
        for {
            var l_root int64 = JSONObject__new_1(l_svgAsJson)
            _ = l_root
            if (jexc != 0) {
    break
    }
            var l_svgValue int64 = jm_opt_1__hS(l_root, SVGAsJSONSimpleLoader__uget_KEY_SVG(this))
            _ = l_svgValue
            if (jexc != 0) {
    break
    }
            var jif_N70919 int64 = 0
    if jt(jb(l_svgValue == 0)) {
    jif_N70919 = l_root
    } else {
    jif_N70919 = jm_asObject_2__hOS__xAny_String(this, l_svgValue, SVGAsJSONSimpleLoader__uget_KEY_SVG(this))
    }
    var l_svg int64 = jif_N70919
            _ = l_svg
            if (jexc != 0) {
    break
    }
            var l_pointVector int64 = BasicArrayListD__new_0()
            _ = l_pointVector
            if (jexc != 0) {
    break
    }
            var l_objectArray int64 = jm_keysAsArray_0(l_svg)
            _ = l_objectArray
            if (jexc != 0) {
    break
    }
            var l_size int64 = jr_alen(l_objectArray)
            _ = l_size
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71140 bool = true
_ = jfirst_N71140
                for {
                    if (!jfirst_N71140) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71140 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                var l_key int64 = jr_aget(l_objectArray, l_index)
                _ = l_key
                if (jexc != 0) {
    break
    }
                var l_value int64 = jm_opt_1__hS(l_svg, l_key)
                _ = l_value
                if (jexc != 0) {
    break
    }
                if jt(jm_equals_1__hS(jgetf_KEY_LINE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)), l_key)) {
                    jm_addShapes_3__hOOU(this, l_pointVector, l_value, jgetf_LINE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)))
                    if (jexc != 0) {
    break
    }
                } else if jt(jm_equals_1__hS(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this), l_key)) {
                    jm_addShapes_3__hOOU(this, l_pointVector, l_value, jgetf_CIRCLE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)))
                    if (jexc != 0) {
    break
    }
                } else if jt(jb(jt(jm_equals_1__hS(jgetf_KEY_RECT(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)), l_key)) || jt(jm_equals_1__hS(jgetf_KEY_RECTANGLE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)), l_key)))) {
                    jm_addShapes_3__hOOU(this, l_pointVector, l_value, jgetf_RECTANGLE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)))
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            return jm_toPoints_1__hO__xBasicArrayList(this, l_pointVector)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_JSONException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jthrow(IllegalArgumentException__new_2(SVGAsJSONSimpleLoader__uget_ERROR_PARSE_SVG_JSON(this), l_e))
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
func SVGAsJSONSimpleLoader__m_addShapes_3__pOOO(this int64, p_pointVector int64, p_value int64, p_shapeType int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
    var l_value int64 = p_value
    _ = l_value
    var l_shapeType int64 = p_shapeType
    _ = l_shapeType
        if jt(jb(jisa(jclass(l_value), jcid_JSONArray))) {
            var l_array int64 = l_value
            _ = l_array
            var l_size int64 = jm_length_0(l_array)
            _ = l_size
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N72035 bool = true
_ = jfirst_N72035
                for {
                    if (!jfirst_N72035) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N72035 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jm_addShape_3__hOUO(this, l_pointVector, jm_opt_1__hI(l_array, l_index), l_shapeType)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_addShape_3__hOOO__xBasicArrayList_Any_ShapeType(this, l_pointVector, l_value, l_shapeType)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_addShape_3__pOOO(this int64, p_pointVector int64, p_value int64, p_shapeType int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
    var l_value int64 = p_value
    _ = l_value
    var l_shapeType int64 = p_shapeType
    _ = l_shapeType
        var l_shape int64 = jm_asObject_2__hOS__xAny_String(this, l_value, jm_getName_0(l_shapeType))
        _ = l_shape
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_shapeType == jgetf_LINE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)))) {
            jm_addLine_2__hOO__xBasicArrayList_JSONObject(this, l_pointVector, l_shape)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_shapeType == jgetf_CIRCLE(SVGAsJSONSimpleLoader__uget_shapeTypeFactory(this)))) {
            jm_addCircle_2__hOO__xBasicArrayList_JSONObject(this, l_pointVector, l_shape)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_addRectangle_2__hOO__xBasicArrayList_JSONObject(this, l_pointVector, l_shape)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_addLine_2__pOO(this int64, p_pointVector int64, p_line int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
    var l_line int64 = p_line
    _ = l_line
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, jm_readInt_2__hOS__xJSONObject_String(this, l_line, SVGAsJSONSimpleLoader__uget_KEY_X1(this)), jm_readInt_2__hOS__xJSONObject_String(this, l_line, SVGAsJSONSimpleLoader__uget_KEY_Y1(this)))
        if (jexc != 0) {
    return 0
    }
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, jm_readInt_2__hOS__xJSONObject_String(this, l_line, SVGAsJSONSimpleLoader__uget_KEY_X2(this)), jm_readInt_2__hOS__xJSONObject_String(this, l_line, SVGAsJSONSimpleLoader__uget_KEY_Y2(this)))
        if (jexc != 0) {
    return 0
    }
        jm_addSeparator_1__hO__xBasicArrayList(this, l_pointVector)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_addCircle_2__pOO(this int64, p_pointVector int64, p_circle int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
    var l_circle int64 = p_circle
    _ = l_circle
        var l_cx int64 = jm_readInt_2__hOS__xJSONObject_String(this, l_circle, SVGAsJSONSimpleLoader__uget_KEY_CX(this))
        _ = l_cx
        if (jexc != 0) {
    return 0
    }
        var l_cy int64 = jm_readInt_2__hOS__xJSONObject_String(this, l_circle, SVGAsJSONSimpleLoader__uget_KEY_CY(this))
        _ = l_cy
        if (jexc != 0) {
    return 0
    }
        var l_radius int64 = jm_readInt_2__hOS__xJSONObject_String(this, l_circle, SVGAsJSONSimpleLoader__uget_KEY_R(this))
        _ = l_radius
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N73127 bool = true
_ = jfirst_N73127
            for {
                if (!jfirst_N73127) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N73127 = false
                if (!jt(jb(l_index <= SVGAsJSONSimpleLoader__uget_CIRCLE_SEGMENTS(this)))) {
                    break
                }
            var l_angle int64 = jd(jf((jd(jf(jd(jf(Math__sget_PI()) * jf(jd(2.0)))) * jf(jl2d(l_index))))) / jf(jl2d(SVGAsJSONSimpleLoader__uget_CIRCLE_SEGMENTS(this))))
            _ = l_angle
            var l_x int64 = ji(Math__s_round_1(jd(jf(jl2d(l_cx)) + jf((jd(jf(Math__s_cos_1(l_angle)) * jf(jl2d(l_radius))))))))
            _ = l_x
            if (jexc != 0) {
    break
    }
            var l_y int64 = ji(Math__s_round_1(jd(jf(jl2d(l_cy)) + jf((jd(jf(Math__s_sin_1(l_angle)) * jf(jl2d(l_radius))))))))
            _ = l_y
            if (jexc != 0) {
    break
    }
            jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, l_x, l_y)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_addSeparator_1__hO__xBasicArrayList(this, l_pointVector)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_addRectangle_2__pOO(this int64, p_pointVector int64, p_rectangle int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
        var l_x int64 = jm_readInt_3__hOSI__xJSONObject_String_int(this, l_rectangle, SVGAsJSONSimpleLoader__uget_KEY_X(this), 0)
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_readInt_3__hOSI__xJSONObject_String_int(this, l_rectangle, SVGAsJSONSimpleLoader__uget_KEY_Y(this), 0)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = jm_readInt_2__hOS__xJSONObject_String(this, l_rectangle, jgetf_WIDTH(SVGAsJSONSimpleLoader__uget_graphicsStrings(this)))
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_readInt_2__hOS__xJSONObject_String(this, l_rectangle, jgetf_HEIGHT(SVGAsJSONSimpleLoader__uget_graphicsStrings(this)))
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, ji(l_x + l_width), l_y)
        if (jexc != 0) {
    return 0
    }
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, ji(l_x + l_width), ji(l_y + l_height))
        if (jexc != 0) {
    return 0
    }
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, l_x, ji(l_y + l_height))
        if (jexc != 0) {
    return 0
    }
        jm_addPoint_3__hOII__xBasicArrayList_int_int(this, l_pointVector, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        jm_addSeparator_1__hO__xBasicArrayList(this, l_pointVector)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_addPoint_3__pOII(this int64, p_pointVector int64, p_x int64, p_y int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_add_1__hA(l_pointVector, jr_aput(jr_aput(jr_newArray(2), 0, l_x), 1, l_y))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_addSeparator_1__pO(this int64, p_pointVector int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
        jm_add_1__hA(l_pointVector, jr_aput(jr_aput(jr_newArray(2), 0, jr_aget(SVGAsJSONSimpleLoader__uget_SHAPE_SEPARATOR(this), 0)), 1, jr_aget(SVGAsJSONSimpleLoader__uget_SHAPE_SEPARATOR(this), 1)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_readInt_2__pOS(this int64, p_anyType int64, p_key int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_key int64 = p_key
    _ = l_key
        var l_value int64 = jm_get_1__hS(l_anyType, l_key)
        _ = l_value
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_value == 0)) {
            jthrow(IllegalArgumentException__new_1(jr_concat(SVGAsJSONSimpleLoader__uget_ERROR_MISSING_KEY_PREFIX(this), l_key)))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toInt_2__hOS__xAny_String(this, l_value, l_key)
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_readInt_3__pOSI(this int64, p_anyType int64, p_key int64, p_defaultValue int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_key int64 = p_key
    _ = l_key
    var l_defaultValue int64 = p_defaultValue
    _ = l_defaultValue
        for {
            if jt(jm_has_1__hS(l_anyType, l_key)) {
                var l_value int64 = jm_get_1__hS(l_anyType, l_key)
                _ = l_value
                if (jexc != 0) {
    break
    }
                return jm_toInt_2__hOS__xAny_String(this, l_value, l_key)
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_printStackTrace_0(l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        return l_defaultValue
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_toInt_2__pOS(this int64, p_value int64, p_key int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_key int64 = p_key
    _ = l_key
        if jt(jb(jisa(jclass(l_value), jcid_Number))) {
            return ji(Math__s_round_1(jm_doubleValue_0((l_value))))
        }
        if jt(jb(jisa(jclass(l_value), jcid_String))) {
            return ji(Math__s_round_1(Double__s_parseDouble_1__hO__xString(l_value)))
        }
        jthrow(IllegalArgumentException__new_1(jr_concat(SVGAsJSONSimpleLoader__uget_ERROR_INVALID_NUMBER_PREFIX(this), l_key)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_asObject_2__pOS(this int64, p_value int64, p_name int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_name int64 = p_name
    _ = l_name
        if jt(jb(jisa(jclass(l_value), jcid_JSONObject))) {
            return l_value
        }
        jthrow(IllegalArgumentException__new_1(jr_concat(SVGAsJSONSimpleLoader__uget_ERROR_EXPECTED_OBJECT_PREFIX(this), l_name)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__m_toPoints_1__pO(this int64, p_pointVector int64) int64 {
    var l_pointVector int64 = p_pointVector
    _ = l_pointVector
        if jt(jb(jm_size_0(l_pointVector) == 0)) {
            return SVGAsJSONSimpleLoader__uget_EMPTY_POINTS(this)
        }
        var l_points int64 = jr_newArray2(jm_size_0(l_pointVector), 2)
        _ = l_points
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75757 bool = true
_ = jfirst_N75757
            for {
                if (!jfirst_N75757) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75757 = false
                if (!jt(jb(l_index < jm_size_0(l_pointVector)))) {
                    break
                }
            var l_point int64 = jm_get_1__hI(l_pointVector, l_index)
            _ = l_point
            if (jexc != 0) {
    break
    }
            jr_aset(l_points, l_index, l_point)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_points
    return 0
    return 0
}
func SVGAsJSONSimpleLoader__s_main_1__pA(p_args int64) int64 {
    SVGAsJSONSimpleLoader__clinit()
    var l_args int64 = p_args
    _ = l_args
        var l_svgAsJson int64 = jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_caf6a41c99ef, "{\"svg\": {\x0a"), jr_literal(&jls_bc18f31156e8, "    \"rect\": {\x0a")), jr_literal(&jls_d00176d877a5, "        \"width\": 20,\x0a")), jr_literal(&jls_5c51df5bbb6d, "        \"fill\": \"#008c00\",\x0a")), jr_literal(&jls_ef5af9eb3822, "        \"height\": 20\x0a")), jr_literal(&jls_0d648c768d6c, "    },\x0a")), jr_literal(&jls_1998c15025ca, "    \"xmlns\": \"http://www.w3.org/2000/svg\",\x0a")), jr_literal(&jls_b05357cab645, "    \"width\": 20,\x0a")), jr_literal(&jls_47749b90feb4, "    \"height\": 20\x0a")), jr_literal(&jls_b4cbccd99a3a, "}}\x0a"))
        _ = l_svgAsJson
        var l_points int64 = jm_load_1__hS(SVGAsJSONSimpleLoader__s_getInstance_0(), l_svgAsJson)
        _ = l_points
        if (jexc != 0) {
    return 0
    }
        var l_stringBuilder int64 = StringMaker__new_0()
        _ = l_stringBuilder
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_points)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N76316 bool = true
_ = jfirst_N76316
            for {
                if (!jfirst_N76316) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N76316 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_size2 int64 = jr_alen(jr_aget(l_points, l_index))
            _ = l_size2
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N76382 bool = true
_ = jfirst_N76382
                for {
                    if (!jfirst_N76382) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N76382 = false
                    if (!jt(jb(l_index2 < l_size2))) {
                        break
                    }
                jm_appendint_1__hU(l_stringBuilder, ji(jr_aget(jr_aget(l_points, l_index), l_index2)))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuilder, jgetf_COMMA(CommonSeps__s_getInstance_0()))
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
        jr_println(jm_toString_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_c1903d6ec375 int64 = 0
var jls_3ddda0baf568 int64 = 0
var jls_9113f9661251 int64 = 0
var jls_af37caf2133f int64 = 0
var jls_89877d030c29 int64 = 0
var jls_6d50de580a7a int64 = 0
var jls_3d8dc008ab13 int64 = 0
var jls_59e6c6fecfab int64 = 0
var jls_b9114db346a8 int64 = 0
var jls_db943efe512e int64 = 0
var jls_5e89f7610fb9 int64 = 0
var jls_1a9405a41578 int64 = 0
var jls_caf6a41c99ef int64 = 0
var jls_bc18f31156e8 int64 = 0
var jls_d00176d877a5 int64 = 0
var jls_5c51df5bbb6d int64 = 0
var jls_ef5af9eb3822 int64 = 0
var jls_0d648c768d6c int64 = 0
var jls_1998c15025ca int64 = 0
var jls_b05357cab645 int64 = 0
var jls_47749b90feb4 int64 = 0
var jls_b4cbccd99a3a int64 = 0

