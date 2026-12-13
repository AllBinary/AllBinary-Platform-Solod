// Generated Code Do Not Modify
// jpackage org.allbinary.animation

// jclass PolygonRasterizer extends Object
var PolygonRasterizer__sinit int64 = 0
var PolygonRasterizer__sv_instance int64 = 0
func PolygonRasterizer__sget_instance() int64 {
    PolygonRasterizer__clinit()
    return PolygonRasterizer__sv_instance
    return 0
}
func PolygonRasterizer__sset_instance(v int64) int64 {
    PolygonRasterizer__clinit()
    PolygonRasterizer__sv_instance = v
    return v
    return 0
}
func PolygonRasterizer__clinit() int64 {
    if (PolygonRasterizer__sinit != 0) {
        return 0
    }
    PolygonRasterizer__sinit = 1
    Object__clinit()
    PolygonRasterizer__sv_instance = PolygonRasterizer__new_0()
    return 0
    return 0
}
func PolygonRasterizer__initFields(this int64) int64 {
    return 0
    return 0
}
func PolygonRasterizer__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PolygonRasterizer__initFields(this)
    return 0
}
func PolygonRasterizer__new_0() int64 {
    PolygonRasterizer__clinit()
    var this int64 = jnew(jcid_PolygonRasterizer, jsize_PolygonRasterizer)
    _ = this
    PolygonRasterizer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PolygonRasterizer__s_getInstance_0() int64 {
    PolygonRasterizer__clinit()
        return PolygonRasterizer__sget_instance()
    return 0
    return 0
}
func PolygonRasterizer__m_getPixelBuffer_6__pSAAAII(this int64, p_svgPath int64, p_pathX int64, p_pathY int64, p_pixelBuffer int64, p_width int64, p_height int64) int64 {
    var l_svgPath int64 = p_svgPath
    _ = l_svgPath
    var l_pathX int64 = p_pathX
    _ = l_pathX
    var l_pathY int64 = p_pathY
    _ = l_pathY
    var l_pixelBuffer int64 = p_pixelBuffer
    _ = l_pixelBuffer
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_pointCount int64 = PathParser__s_parsePath_4__hSAAI(l_svgPath, l_pathX, l_pathY, jr_alen(l_pathX))
        _ = l_pointCount
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N66157 bool = true
_ = jfirst_N66157
            for {
                if (!jfirst_N66157) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N66157 = false
                if (!jt(jb(l_i < jr_alen(l_pixelBuffer)))) {
                    break
                }
            jr_aset(l_pixelBuffer, l_i, ji(4294967295))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_fillPolygon_7__hAAIAIII(PolygonRasterizer__s_getInstance_0(), l_pathX, l_pathY, l_pointCount, l_pixelBuffer, l_width, l_height, ji(4294902015))
        if (jexc != 0) {
    return 0
    }
        return l_pixelBuffer
    return 0
    return 0
}
func PolygonRasterizer__m_fillPolygon_7__pAAIAIII(this int64, p_polyX int64, p_polyY int64, p_numPoints int64, p_buffer int64, p_width int64, p_height int64, p_colorRGB int64) int64 {
    var l_polyX int64 = p_polyX
    _ = l_polyX
    var l_polyY int64 = p_polyY
    _ = l_polyY
    var l_numPoints int64 = p_numPoints
    _ = l_numPoints
    var l_buffer int64 = p_buffer
    _ = l_buffer
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_colorRGB int64 = p_colorRGB
    _ = l_colorRGB
        if jt(jb(l_numPoints < 3)) {
            return 0
        }
        var l_fixedPoint int64 = FixedPoint__s_getInstance_0()
        _ = l_fixedPoint
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = jr_newArray(l_numPoints)
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jr_newArray(l_numPoints)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_minY int64 = l_height
        _ = l_minY
        var l_maxY int64 = 0
        _ = l_maxY
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N66767 bool = true
_ = jfirst_N66767
            for {
                if (!jfirst_N66767) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N66767 = false
                if (!jt(jb(l_i < l_numPoints))) {
                    break
                }
            jr_aset(l_x, l_i, jm_toInt_1__hI(l_fixedPoint, jr_aget(l_polyX, l_i)))
            if (jexc != 0) {
    break
    }
            jr_aset(l_y, l_i, jm_toInt_1__hI(l_fixedPoint, jr_aget(l_polyY, l_i)))
            if (jexc != 0) {
    break
    }
            if jt(jb(jr_aget(l_y, l_i) < l_minY)) {
                l_minY = jr_aget(l_y, l_i)
            if (jexc != 0) {
    break
    }
            }
            if jt(jb(jr_aget(l_y, l_i) > l_maxY)) {
                l_maxY = jr_aget(l_y, l_i)
            if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_minY < 0)) {
            l_minY = 0
        }
        if jt(jb(l_maxY >= l_height)) {
            l_maxY = ji(l_height - 1)
        }
        var l_scanlineX int64 = jr_newArray(l_numPoints)
        _ = l_scanlineX
        if (jexc != 0) {
    return 0
    }
        {
            var l_scanY int64 = l_minY
        _ = l_scanY
            var jfirst_N67285 bool = true
_ = jfirst_N67285
            for {
                if (!jfirst_N67285) {
                    l_scanY = ji(l_scanY + 1)
                }
                jfirst_N67285 = false
                if (!jt(jb(l_scanY <= l_maxY))) {
                    break
                }
            var l_intersectCount int64 = 0
            _ = l_intersectCount
            {
                var l_i int64 = 0
            _ = l_i
                var jfirst_N67320 bool = true
_ = jfirst_N67320
                for {
                    if (!jfirst_N67320) {
                        l_i = ji(l_i + 1)
                    }
                    jfirst_N67320 = false
                    if (!jt(jb(l_i < l_numPoints))) {
                        break
                    }
                var l_next int64 = jirem((ji(l_i + 1)), l_numPoints)
                _ = l_next
                var l_x1 int64 = jr_aget(l_x, l_i)
                _ = l_x1
                var l_y1 int64 = jr_aget(l_y, l_i)
                _ = l_y1
                if (jexc != 0) {
    break
    }
                var l_x2 int64 = jr_aget(l_x, l_next)
                _ = l_x2
                var l_y2 int64 = jr_aget(l_y, l_next)
                _ = l_y2
                if (jexc != 0) {
    break
    }
                if jt(jb(jt((jb(jt(jb(l_y1 < l_scanY)) && jt(jb(l_y2 >= l_scanY))))) || jt((jb(jt(jb(l_y2 < l_scanY)) && jt(jb(l_y1 >= l_scanY))))))) {
                    if jt(jb(l_y2 != l_y1)) {
                        var l_interX int64 = ji(l_x1 + jidiv(ji((ji(l_scanY - l_y1)) * (ji(l_x2 - l_x1))), (ji(l_y2 - l_y1))))
                        _ = l_interX
                        jr_aset(l_scanlineX, jr_postinc(&l_intersectCount), l_interX)
                        if (jexc != 0) {
    break
    }
                    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            {
                var l_i int64 = 0
            _ = l_i
                var jfirst_N67922 bool = true
_ = jfirst_N67922
                for {
                    if (!jfirst_N67922) {
                        l_i = ji(l_i + 1)
                    }
                    jfirst_N67922 = false
                    if (!jt(jb(l_i < ji(l_intersectCount - 1)))) {
                        break
                    }
                {
                    var l_j int64 = ji(l_i + 1)
                _ = l_j
                    var jfirst_N67930 bool = true
_ = jfirst_N67930
                    for {
                        if (!jfirst_N67930) {
                            l_j = ji(l_j + 1)
                        }
                        jfirst_N67930 = false
                        if (!jt(jb(l_j < l_intersectCount))) {
                            break
                        }
                    if jt(jb(jr_aget(l_scanlineX, l_i) > jr_aget(l_scanlineX, l_j))) {
                        var l_temp int64 = jr_aget(l_scanlineX, l_i)
                        _ = l_temp
                        if (jexc != 0) {
    break
    }
                        jr_aset(l_scanlineX, l_i, jr_aget(l_scanlineX, l_j))
                        if (jexc != 0) {
    break
    }
                        jr_aset(l_scanlineX, l_j, l_temp)
                        if (jexc != 0) {
    break
    }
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
            {
                var l_i int64 = 0
            _ = l_i
                var jfirst_N68281 bool = true
_ = jfirst_N68281
                for {
                    if (!jfirst_N68281) {
                        l_i = ji(l_i + 2)
                    }
                    jfirst_N68281 = false
                    if (!jt(jb(l_i < l_intersectCount))) {
                        break
                    }
                if jt(jb(ji(l_i + 1) >= l_intersectCount)) {
                    break
                }
                var l_startX int64 = jr_aget(l_scanlineX, l_i)
                _ = l_startX
                if (jexc != 0) {
    break
    }
                var l_endX int64 = jr_aget(l_scanlineX, ji(l_i + 1))
                _ = l_endX
                if (jexc != 0) {
    break
    }
                if jt(jb(l_startX < 0)) {
                    l_startX = 0
                }
                if jt(jb(l_endX >= l_width)) {
                    l_endX = ji(l_width - 1)
                }
                var l_rowOffset int64 = ji(l_scanY * l_width)
                _ = l_rowOffset
                {
                    var l_pixelX int64 = l_startX
                _ = l_pixelX
                    var jfirst_N68566 bool = true
_ = jfirst_N68566
                    for {
                        if (!jfirst_N68566) {
                            l_pixelX = ji(l_pixelX + 1)
                        }
                        jfirst_N68566 = false
                        if (!jt(jb(l_pixelX <= l_endX))) {
                            break
                        }
                    jr_aset(l_buffer, ji(l_rowOffset + l_pixelX), l_colorRGB)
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
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PolygonRasterizer__m_main_1__pA(this int64, p_args int64) int64 {
    var l_args int64 = p_args
    _ = l_args
        var l_width int64 = 100
        _ = l_width
        var l_height int64 = 100
        _ = l_height
        var l_pathX int64 = jr_newArray(200)
        _ = l_pathX
        if (jexc != 0) {
    return 0
    }
        var l_pathY int64 = jr_newArray(200)
        _ = l_pathY
        if (jexc != 0) {
    return 0
    }
        var l_pixelBuffer int64 = jr_newArray(ji(l_width * l_height))
        _ = l_pixelBuffer
        if (jexc != 0) {
    return 0
    }
        var l_svgPath int64 = jr_literal(&jls_98576152512e, "M 32.139812,81.554575 14.450128,74.294372 V 50.000034 25.705697 l 17.73231,-7.268329 C 41.935209,14.439788 49.953112,11.168898 50,11.168723 c 0.04689,-1.74e-4 8.064791,3.270238 17.817562,7.267583 l 17.73231,7.267899 V 50 74.295795 l -17.73231,7.2679 c -9.752771,3.997344 -17.789855,7.264116 -17.860188,7.259492 -0.07033,-0.0046 -8.088235,-3.275499 -17.817562,-7.268612 z")
        _ = l_svgPath
        jm_getPixelBuffer_6__hSAAAII(PolygonRasterizer__s_getInstance_0(), l_svgPath, l_pathX, l_pathY, l_pixelBuffer, l_width, l_height)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_98576152512e int64 = 0

