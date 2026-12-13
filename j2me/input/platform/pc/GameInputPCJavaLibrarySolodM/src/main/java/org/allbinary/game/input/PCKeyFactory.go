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
// jpackage org.allbinary.game.input

// jclass PCKeyFactory extends Object
// jfield PCKeyFactory keyEventWrapper UNKNOWN ENTER _A _B _C _D _E _F _G _H _I _J _K _L _M _N _O _P _Q _R _S _T _U _V _W _X _Y _Z a b c d e f g h i j k l m n o p q r s t u v w x y z ZERO ONE TWO THREE FOUR FIVE SIX SEVEN EIGHT NINE DPAD_UP DPAD_DOWN DPAD_LEFT DPAD_RIGHT DPAD_UP2 DPAD_DOWN2 DPAD_LEFT2 DPAD_RIGHT2 COMMA SPACE DEL STAR QUESTION PERIOD ESCAPE BACK_SPACE
var PCKeyFactory__sinit int64 = 0
var PCKeyFactory__sv_SINGLETON int64 = 0
func PCKeyFactory__sget_SINGLETON() int64 {
    PCKeyFactory__clinit()
    return PCKeyFactory__sv_SINGLETON
    return 0
}
func PCKeyFactory__sset_SINGLETON(v int64) int64 {
    PCKeyFactory__clinit()
    PCKeyFactory__sv_SINGLETON = v
    return v
    return 0
}
func PCKeyFactory__clinit() int64 {
    if (PCKeyFactory__sinit != 0) {
        return 0
    }
    PCKeyFactory__sinit = 1
    Object__clinit()
    PCKeyFactory__sv_SINGLETON = PCKeyFactory__new_0()
    return 0
    return 0
}
func PCKeyFactory__initFields(this int64) int64 {
    PCKeyFactory__uset_keyEventWrapper(this, ABKeyEventWrapper__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_UNKNOWN(this, PCGameKey__new_2(jgetf_VK_UNDEFINED(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_d8c938950567, "UNKNOWN")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_ENTER(this, PCGameKey__new_2(5, jr_literal(&jls_06146dd18a5d, "Enter")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__A(this, PCGameKey__new_2(jgetf_VK_A(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_82edce195c3f, "A")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__B(this, PCGameKey__new_2(jgetf_VK_B(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_a72ecf67cdea, "B")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__C(this, PCGameKey__new_2(jgetf_VK_C(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_4d036fd58ceb, "C")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__D(this, PCGameKey__new_2(jgetf_VK_D(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_4d388c1af268, "D")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__E(this, PCGameKey__new_2(jgetf_VK_E(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_77155a229c4d, "E")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__F(this, PCGameKey__new_2(jgetf_VK_F(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_5936743c1a07, "F")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__G(this, PCGameKey__new_2(jgetf_VK_G(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_ae06b399639d, "G")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__H(this, PCGameKey__new_2(jgetf_VK_H(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_838f26636754, "H")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__I(this, PCGameKey__new_2(jgetf_VK_I(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_95b7ee08b44a, "I")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__J(this, PCGameKey__new_2(jgetf_VK_J(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_5cd3ac6adbc8, "J")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__K(this, PCGameKey__new_2(jgetf_VK_K(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_9fe649d2f209, "K")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__L(this, PCGameKey__new_2(jgetf_VK_L(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_8dc55abcd2e0, "L")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__M(this, PCGameKey__new_2(jgetf_VK_M(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_d78d67663837, "M")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__N(this, PCGameKey__new_2(jgetf_VK_N(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_1451d3a97a34, "N")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__O(this, PCGameKey__new_2(jgetf_VK_O(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_a76db034203b, "O")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__P(this, PCGameKey__new_2(jgetf_VK_P(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_af6e7adeb991, "P")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__Q(this, PCGameKey__new_2(jgetf_VK_Q(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_b104b65dc6e6, "Q")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__R(this, PCGameKey__new_2(jgetf_VK_R(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_c371959532a6, "R")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__S(this, PCGameKey__new_2(jgetf_VK_S(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_0f9d6cd345c5, "S")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__T(this, PCGameKey__new_2(jgetf_VK_T(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_d3a5591d15f3, "T")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__U(this, PCGameKey__new_2(jgetf_VK_U(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_f80628623e82, "U")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__V(this, PCGameKey__new_2(jgetf_VK_V(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_cbad6fdbd678, "V")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__W(this, PCGameKey__new_2(jgetf_VK_W(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_ba5a67fc62aa, "W")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__X(this, PCGameKey__new_2(jgetf_VK_X(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_28ad8ec75972, "X")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__Y(this, PCGameKey__new_2(jgetf_VK_Y(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_0c80fd9a9295, "Y")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset__Z(this, PCGameKey__new_2(jgetf_VK_Z(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_78d380d5ebd0, "Z")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_a(this, PCGameKey__new_2(97, jr_literal(&jls_6067924ae1b1, "a")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_b(this, PCGameKey__new_2(98, jr_literal(&jls_5010cec3765a, "b")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_c(this, PCGameKey__new_2(99, jr_literal(&jls_df4116d5d398, "c")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_d(this, PCGameKey__new_2(100, jr_literal(&jls_e2d050033796, "d")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_e(this, PCGameKey__new_2(101, jr_literal(&jls_08c3f40319d9, "e")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_f(this, PCGameKey__new_2(102, jr_literal(&jls_03270c77cf7a, "f")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_g(this, PCGameKey__new_2(103, jr_literal(&jls_8fd926da8d14, "g")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_h(this, PCGameKey__new_2(104, jr_literal(&jls_4ee04dbd2d27, "h")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_i(this, PCGameKey__new_2(105, jr_literal(&jls_2bba43160fe1, "i")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_j(this, PCGameKey__new_2(106, jr_literal(&jls_6afedcedeb53, "j")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_k(this, PCGameKey__new_2(107, jr_literal(&jls_b1a10660802b, "k")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_l(this, PCGameKey__new_2(108, jr_literal(&jls_8a3a58542b01, "l")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_m(this, PCGameKey__new_2(109, jr_literal(&jls_c1822957be90, "m")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_n(this, PCGameKey__new_2(110, jr_literal(&jls_7bb7a2937944, "n")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_o(this, PCGameKey__new_2(111, jr_literal(&jls_c4f909c8a202, "o")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_p(this, PCGameKey__new_2(112, jr_literal(&jls_562528a52d29, "p")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_q(this, PCGameKey__new_2(113, jr_literal(&jls_536adf906b7d, "q")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_r(this, PCGameKey__new_2(114, jr_literal(&jls_59e6c6fecfab, "r")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_s(this, PCGameKey__new_2(115, jr_literal(&jls_c5b15f346c83, "s")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_t(this, PCGameKey__new_2(116, jr_literal(&jls_084b7ec354aa, "t")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_u(this, PCGameKey__new_2(117, jr_literal(&jls_b474699f74b0, "u")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_v(this, PCGameKey__new_2(118, jr_literal(&jls_59b943d2fe6a, "v")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_w(this, PCGameKey__new_2(119, jr_literal(&jls_4e826a32ca00, "w")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_x(this, PCGameKey__new_2(120, jgetf_X(PositionStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_y(this, PCGameKey__new_2(121, jgetf_Y(PositionStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_z(this, PCGameKey__new_2(122, jr_literal(&jls_3f03ab13eb9b, "z")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_ZERO(this, PCGameKey__new_2(jgetf_VK_0(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_ONE(this, PCGameKey__new_2(jgetf_VK_1(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_ONE(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_TWO(this, PCGameKey__new_2(jgetf_VK_2(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_TWO(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_THREE(this, PCGameKey__new_2(jgetf_VK_3(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_THREE(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_FOUR(this, PCGameKey__new_2(jgetf_VK_4(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_FOUR(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_FIVE(this, PCGameKey__new_2(jgetf_VK_5(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_FIVE(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_SIX(this, PCGameKey__new_2(jgetf_VK_6(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_SIX(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_SEVEN(this, PCGameKey__new_2(jgetf_VK_7(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_SEVEN(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_EIGHT(this, PCGameKey__new_2(jgetf_VK_8(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_EIGHT(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_NINE(this, PCGameKey__new_2(jgetf_VK_9(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_NINE(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_UP(this, PCGameKey__new_2(jgetf_VK_UP(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_UP(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_DOWN(this, PCGameKey__new_2(jgetf_VK_DOWN(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_DOWN(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_LEFT(this, PCGameKey__new_2(jgetf_VK_LEFT(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_LEFT(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_RIGHT(this, PCGameKey__new_2(jgetf_VK_RIGHT(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_RIGHT(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_UP2(this, PCKeyFactory__uget_DPAD_UP(this))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_DOWN2(this, PCKeyFactory__uget_DPAD_DOWN(this))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_LEFT2(this, PCKeyFactory__uget_DPAD_LEFT(this))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DPAD_RIGHT2(this, PCKeyFactory__uget_DPAD_RIGHT(this))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_COMMA(this, PCGameKey__new_2(jgetf_VK_COMMA(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_ec1017523eb7, "COMMA")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_SPACE(this, PCGameKey__new_2(jgetf_VK_SPACE(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_edc74bd70df7, "SPACE")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_DEL(this, PCGameKey__new_2(jgetf_VK_DELETE(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_0b4000dd7ce4, "DEL")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_STAR(this, PCGameKey__new_2(42, jgetf_STAR(CommonPhoneStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_QUESTION(this, PCGameKey__new_2(47, jr_literal(&jls_949e7ddfebb3, "?")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_PERIOD(this, PCGameKey__new_2(jgetf_VK_PERIOD(PCKeyFactory__uget_keyEventWrapper(this)), jgetf_PERIOD(CommonSeps__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_ESCAPE(this, PCGameKey__new_2(jgetf_VK_ESCAPE(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_9c28dd778384, "Esc")))
    if (jexc != 0) {
        return 0
    }
    PCKeyFactory__uset_BACK_SPACE(this, PCGameKey__new_2(jgetf_VK_BACK_SPACE(PCKeyFactory__uget_keyEventWrapper(this)), jr_literal(&jls_4ab700050229, "Backspace")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PCKeyFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PCKeyFactory__initFields(this)
    return 0
}
func PCKeyFactory__new_0() int64 {
    PCKeyFactory__clinit()
    var this int64 = jnew(jcid_PCKeyFactory, jsize_PCKeyFactory)
    _ = this
    PCKeyFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PCKeyFactory__s_getInstance_0() int64 {
    PCKeyFactory__clinit()
        return PCKeyFactory__sget_SINGLETON()
    return 0
    return 0
}
func PCKeyFactory__m_isSubmission_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(l_input == PCKeyFactory__uget_ENTER(this))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isDelete_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(l_input == PCKeyFactory__uget_DEL(this))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isBackSpace_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(l_input == PCKeyFactory__uget_BACK_SPACE(this))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isUp_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(jt(jb(l_input == PCKeyFactory__uget_DPAD_UP(this))) || jt(jb(l_input == PCKeyFactory__uget_DPAD_UP2(this))))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isDown_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(jt(jb(l_input == PCKeyFactory__uget_DPAD_DOWN(this))) || jt(jb(l_input == PCKeyFactory__uget_DPAD_DOWN2(this))))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isLeft_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(jt(jb(l_input == PCKeyFactory__uget_DPAD_LEFT(this))) || jt(jb(l_input == PCKeyFactory__uget_DPAD_LEFT2(this))))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isRight_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(jt(jb(l_input == PCKeyFactory__uget_DPAD_RIGHT(this))) || jt(jb(l_input == PCKeyFactory__uget_DPAD_RIGHT2(this))))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PCKeyFactory__m_isEnter_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        if jt(jb(l_input == PCKeyFactory__uget_ENTER(this))) {
            return 1
        }
        return 0
    return 0
    return 0
}
var jls_d8c938950567 int64 = 0
var jls_06146dd18a5d int64 = 0
var jls_82edce195c3f int64 = 0
var jls_a72ecf67cdea int64 = 0
var jls_4d036fd58ceb int64 = 0
var jls_4d388c1af268 int64 = 0
var jls_77155a229c4d int64 = 0
var jls_5936743c1a07 int64 = 0
var jls_ae06b399639d int64 = 0
var jls_838f26636754 int64 = 0
var jls_95b7ee08b44a int64 = 0
var jls_5cd3ac6adbc8 int64 = 0
var jls_9fe649d2f209 int64 = 0
var jls_8dc55abcd2e0 int64 = 0
var jls_d78d67663837 int64 = 0
var jls_1451d3a97a34 int64 = 0
var jls_a76db034203b int64 = 0
var jls_af6e7adeb991 int64 = 0
var jls_b104b65dc6e6 int64 = 0
var jls_c371959532a6 int64 = 0
var jls_0f9d6cd345c5 int64 = 0
var jls_d3a5591d15f3 int64 = 0
var jls_f80628623e82 int64 = 0
var jls_cbad6fdbd678 int64 = 0
var jls_ba5a67fc62aa int64 = 0
var jls_28ad8ec75972 int64 = 0
var jls_0c80fd9a9295 int64 = 0
var jls_78d380d5ebd0 int64 = 0
var jls_6067924ae1b1 int64 = 0
var jls_5010cec3765a int64 = 0
var jls_df4116d5d398 int64 = 0
var jls_e2d050033796 int64 = 0
var jls_08c3f40319d9 int64 = 0
var jls_03270c77cf7a int64 = 0
var jls_8fd926da8d14 int64 = 0
var jls_4ee04dbd2d27 int64 = 0
var jls_2bba43160fe1 int64 = 0
var jls_6afedcedeb53 int64 = 0
var jls_b1a10660802b int64 = 0
var jls_8a3a58542b01 int64 = 0
var jls_c1822957be90 int64 = 0
var jls_7bb7a2937944 int64 = 0
var jls_c4f909c8a202 int64 = 0
var jls_562528a52d29 int64 = 0
var jls_536adf906b7d int64 = 0
var jls_59e6c6fecfab int64 = 0
var jls_c5b15f346c83 int64 = 0
var jls_084b7ec354aa int64 = 0
var jls_b474699f74b0 int64 = 0
var jls_59b943d2fe6a int64 = 0
var jls_4e826a32ca00 int64 = 0
var jls_3f03ab13eb9b int64 = 0
var jls_ec1017523eb7 int64 = 0
var jls_edc74bd70df7 int64 = 0
var jls_0b4000dd7ce4 int64 = 0
var jls_949e7ddfebb3 int64 = 0
var jls_9c28dd778384 int64 = 0
var jls_4ab700050229 int64 = 0

