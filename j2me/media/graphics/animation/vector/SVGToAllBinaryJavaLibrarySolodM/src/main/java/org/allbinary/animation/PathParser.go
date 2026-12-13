// Generated Code Do Not Modify
// jpackage org.allbinary.animation

// jclass PathParser extends Object
var PathParser__sinit int64 = 0
func PathParser__clinit() int64 {
    if (PathParser__sinit != 0) {
        return 0
    }
    PathParser__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PathParser__initFields(this int64) int64 {
    return 0
    return 0
}
func PathParser__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PathParser__initFields(this)
    return 0
}
func PathParser__new_0() int64 {
    PathParser__clinit()
    var this int64 = jnew(jcid_PathParser, jsize_PathParser)
    _ = this
    PathParser__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathParser__s_tokenize_1__pS(p_d int64) int64 {
    PathParser__clinit()
    var l_d int64 = p_d
    _ = l_d
        var l_tokens int64 = BasicArrayListD__new_0()
        _ = l_tokens
        if (jexc != 0) {
    return 0
    }
        var l_sb int64 = StringBuffer__new_0()
        _ = l_sb
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N67749 bool = true
_ = jfirst_N67749
            for {
                if (!jfirst_N67749) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N67749 = false
                if (!jt(jb(l_i < jm_length_0(l_d)))) {
                    break
                }
            var l_c int64 = jm_charAt_1__hI(l_d, l_i)
            _ = l_c
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(l_c == 32)) || jt(jb(l_c == 44)))) || jt(jb(l_c == 9)))) || jt(jb(l_c == 10)))) || jt(jb(l_c == 13)))) {
                if jt(jb(jm_length_0(l_sb) > 0)) {
                    jm_add_1__hS(l_tokens, jm_toString_0(l_sb))
                    if (jexc != 0) {
    break
    }
                    jm_setLength_1__hI(l_sb, 0)
                    if (jexc != 0) {
    break
    }
                }
            } else if jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(l_c == 77)) || jt(jb(l_c == 109)))) || jt(jb(l_c == 76)))) || jt(jb(l_c == 108)))) || jt(jb(l_c == 86)))) || jt(jb(l_c == 118)))) || jt(jb(l_c == 67)))) || jt(jb(l_c == 99)))) || jt(jb(l_c == 90)))) || jt(jb(l_c == 122)))) {
                if jt(jb(jm_length_0(l_sb) > 0)) {
                    jm_add_1__hS(l_tokens, jm_toString_0(l_sb))
                    if (jexc != 0) {
    break
    }
                    jm_setLength_1__hI(l_sb, 0)
                    if (jexc != 0) {
    break
    }
                }
                jm_add_1__hS(l_tokens, jr_strOfChar(l_c))
                if (jexc != 0) {
    break
    }
            } else {
                jm_append_1(l_sb, jr_strOfChar(l_c))
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_length_0(l_sb) > 0)) {
            jm_add_1__hS(l_tokens, jm_toString_0(l_sb))
        if (jexc != 0) {
    return 0
    }
        }
        var l_res int64 = jr_newArray(jm_size_0(l_tokens))
        _ = l_res
        if (jexc != 0) {
    return 0
    }
        jm_toArrayType_1__hA(l_tokens, l_res)
        if (jexc != 0) {
    return 0
    }
        return l_res
    return 0
    return 0
}
func PathParser__s_parsePath_4__pSAAI(p_d int64, p_outX int64, p_outY int64, p_maxPoints int64) int64 {
    PathParser__clinit()
    var l_d int64 = p_d
    _ = l_d
    var l_outX int64 = p_outX
    _ = l_outX
    var l_outY int64 = p_outY
    _ = l_outY
    var l_maxPoints int64 = p_maxPoints
    _ = l_maxPoints
        var l_tokens int64 = PathParser__s_tokenize_1__hS(l_d)
        _ = l_tokens
        if (jexc != 0) {
    return 0
    }
        var l_count int64 = jr_aput(jr_newArray(1), 0, 0)
        _ = l_count
        if (jexc != 0) {
    return 0
    }
        var l_fixedPoint int64 = FixedPoint__s_getInstance_0()
        _ = l_fixedPoint
        if (jexc != 0) {
    return 0
    }
        var l_curX int64 = 0
        _ = l_curX
        var l_curY int64 = 0
        _ = l_curY
        var l_startX int64 = 0
        _ = l_startX
        var l_startY int64 = 0
        _ = l_startY
        var l_idx int64 = 0
        _ = l_idx
        for jt(jb(l_idx < jr_alen(l_tokens))) {
            var l_tok int64 = jr_aget(l_tokens, jr_postinc(&l_idx))
            _ = l_tok
            if (jexc != 0) {
    break
    }
            var l_cmd int64 = jm_charAt_1__hI(l_tok, 0)
            _ = l_cmd
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jb(l_cmd == 77)) || jt(jb(l_cmd == 109)))) {
                var l_x int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_x
                if (jexc != 0) {
    break
    }
                var l_y int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_y
                if (jexc != 0) {
    break
    }
                if jt(jb(l_cmd == 109)) {
                    l_x = ji(l_x + l_curX)
                    l_y = ji(l_y + l_curY)
                }
                l_curX = l_x
                l_curY = l_y
                l_startX = l_x
                l_startY = l_y
                jr_aset(l_outX, jr_aget(l_count, 0), l_curX)
                if (jexc != 0) {
    break
    }
                jr_aset(l_outY, jr_aget(l_count, 0), l_curY)
                if (jexc != 0) {
    break
    }
                jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
                if (jexc != 0) {
    break
    }
            } else if jt(jb(jt(jb(l_cmd == 76)) || jt(jb(l_cmd == 108)))) {
                var l_x int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_x
                if (jexc != 0) {
    break
    }
                var l_y int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_y
                if (jexc != 0) {
    break
    }
                if jt(jb(l_cmd == 108)) {
                    l_x = ji(l_x + l_curX)
                    l_y = ji(l_y + l_curY)
                }
                l_curX = l_x
                l_curY = l_y
                jr_aset(l_outX, jr_aget(l_count, 0), l_curX)
                if (jexc != 0) {
    break
    }
                jr_aset(l_outY, jr_aget(l_count, 0), l_curY)
                if (jexc != 0) {
    break
    }
                jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
                if (jexc != 0) {
    break
    }
            } else if jt(jb(jt(jb(l_cmd == 86)) || jt(jb(l_cmd == 118)))) {
                var l_y int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_y
                if (jexc != 0) {
    break
    }
                if jt(jb(l_cmd == 118)) {
                    l_y = ji(l_y + l_curY)
                }
                l_curY = l_y
                jr_aset(l_outX, jr_aget(l_count, 0), l_curX)
                if (jexc != 0) {
    break
    }
                jr_aset(l_outY, jr_aget(l_count, 0), l_curY)
                if (jexc != 0) {
    break
    }
                jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
                if (jexc != 0) {
    break
    }
            } else if jt(jb(jt(jb(l_cmd == 67)) || jt(jb(l_cmd == 99)))) {
                var l_x1 int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_x1
                if (jexc != 0) {
    break
    }
                var l_y1 int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_y1
                if (jexc != 0) {
    break
    }
                var l_x2 int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_x2
                if (jexc != 0) {
    break
    }
                var l_y2 int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_y2
                if (jexc != 0) {
    break
    }
                var l_x3 int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_x3
                if (jexc != 0) {
    break
    }
                var l_y3 int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                _ = l_y3
                if (jexc != 0) {
    break
    }
                if jt(jb(l_cmd == 99)) {
                    l_x1 = ji(l_x1 + l_curX)
                    l_y1 = ji(l_y1 + l_curY)
                    l_x2 = ji(l_x2 + l_curX)
                    l_y2 = ji(l_y2 + l_curY)
                    l_x3 = ji(l_x3 + l_curX)
                    l_y3 = ji(l_y3 + l_curY)
                }
                jm_flattenCubicBezier_12__hIIIIIIIIAAAI(PGUtil__s_getInstance_0(), l_curX, l_curY, l_x1, l_y1, l_x2, l_y2, l_x3, l_y3, l_outX, l_outY, l_count, l_maxPoints)
                if (jexc != 0) {
    break
    }
                l_curX = l_x3
                l_curY = l_y3
            } else if jt(jb(jt(jb(l_cmd == 90)) || jt(jb(l_cmd == 122)))) {
                l_curX = l_startX
                l_curY = l_startY
                jr_aset(l_outX, jr_aget(l_count, 0), l_curX)
                if (jexc != 0) {
    break
    }
                jr_aset(l_outY, jr_aget(l_count, 0), l_curY)
                if (jexc != 0) {
    break
    }
                jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
                if (jexc != 0) {
    break
    }
            }
            for jt(jb(jt(jb(l_idx < jr_alen(l_tokens))) && jt(jnot(PathParser__s_isCommand_1__hS(jr_aget(l_tokens, l_idx)))))) {
                if jt(jb(jt(jb(jt(jb(jt(jb(l_cmd == 77)) || jt(jb(l_cmd == 109)))) || jt(jb(l_cmd == 76)))) || jt(jb(l_cmd == 108)))) {
                    var l_x int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                    _ = l_x
                    if (jexc != 0) {
    break
    }
                    var l_y int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                    _ = l_y
                    if (jexc != 0) {
    break
    }
                    if jt(jb(jt(jb(l_cmd == 109)) || jt(jb(l_cmd == 108)))) {
                        l_x = ji(l_x + l_curX)
                        l_y = ji(l_y + l_curY)
                    }
                    l_curX = l_x
                    l_curY = l_y
                    jr_aset(l_outX, jr_aget(l_count, 0), l_curX)
                    if (jexc != 0) {
    break
    }
                    jr_aset(l_outY, jr_aget(l_count, 0), l_curY)
                    if (jexc != 0) {
    break
    }
                    jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
                    if (jexc != 0) {
    break
    }
                } else if jt(jb(jt(jb(l_cmd == 86)) || jt(jb(l_cmd == 118)))) {
                    var l_y int64 = jm_toFixed_1__hD(l_fixedPoint, Double__s_parseDouble_1__hS(jr_aget(l_tokens, jr_postinc(&l_idx))))
                    _ = l_y
                    if (jexc != 0) {
    break
    }
                    if jt(jb(l_cmd == 118)) {
                        l_y = ji(l_y + l_curY)
                    }
                    l_curY = l_y
                    jr_aset(l_outX, jr_aget(l_count, 0), l_curX)
                    if (jexc != 0) {
    break
    }
                    jr_aset(l_outY, jr_aget(l_count, 0), l_curY)
                    if (jexc != 0) {
    break
    }
                    jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
                    if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
        return jr_aget(l_count, 0)
    return 0
    return 0
}
func PathParser__s_isCommand_1__pS(p_tok int64) int64 {
    PathParser__clinit()
    var l_tok int64 = p_tok
    _ = l_tok
        var l_c int64 = jm_charAt_1__hI(l_tok, 0)
        _ = l_c
        if (jexc != 0) {
    return 0
    }
        return jb(String__m_indexOfChar_1(jr_literal(&jls_b53d88491d90, "MmLlVvCcZz"), l_c) >= 0)
    return 0
    return 0
}
var jls_b53d88491d90 int64 = 0

