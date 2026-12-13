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
// jpackage org.allbinary.string

// jclass CommonSeps extends Object
// jfield CommonSeps NEW_LINE SEMICOLON EQUALS SPACE COMMA COLON PERIOD UNDERSCORE COLON_SEP COMMA_SEP PARENTHESIS_OPEN PARENTHESIS_CLOSE BRACE_OPEN BRACE_CLOSE BRACKET_OPEN BRACKET_CLOSE DASH PERCENT AMPERSAND FORWARD_SLASH BACK_SLASH QUESTION QUOTE QUOTE_END COMMENT INDENT
var CommonSeps__sinit int64 = 0
var CommonSeps__sv_instance int64 = 0
func CommonSeps__sget_instance() int64 {
    CommonSeps__clinit()
    return CommonSeps__sv_instance
    return 0
}
func CommonSeps__sset_instance(v int64) int64 {
    CommonSeps__clinit()
    CommonSeps__sv_instance = v
    return v
    return 0
}
func CommonSeps__clinit() int64 {
    if (CommonSeps__sinit != 0) {
        return 0
    }
    CommonSeps__sinit = 1
    Object__clinit()
    CommonSeps__sv_instance = CommonSeps__new_0()
    return 0
    return 0
}
func CommonSeps__initFields(this int64) int64 {
    CommonSeps__uset_NEW_LINE(this, jr_literal(&jls_054a38452a08, "\x0a"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_SEMICOLON(this, jr_literal(&jls_23b60981aab9, ";"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_EQUALS(this, jr_literal(&jls_5092420e388b, "="))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_SPACE(this, jr_literal(&jls_fcc3d7489d15, " "))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_COMMA(this, jr_literal(&jls_de2fce482459, ","))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_COLON(this, jr_literal(&jls_5d70ad090a95, ":"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_PERIOD(this, jr_literal(&jls_9d9b854aaf42, "."))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_UNDERSCORE(this, jr_literal(&jls_25d24bba75a0, "_"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_COLON_SEP(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CommonSeps__uget_COLON(this)), CommonSeps__uget_SPACE(this))))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_COMMA_SEP(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), CommonSeps__uget_COMMA(this)), CommonSeps__uget_SPACE(this))))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_PARENTHESIS_OPEN(this, jr_literal(&jls_7b0f3af98374, "("))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_PARENTHESIS_CLOSE(this, jr_literal(&jls_ba7404b76eea, ")"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_BRACE_OPEN(this, jr_literal(&jls_8cc2730ce597, "{"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_BRACE_CLOSE(this, jr_literal(&jls_8e97829ad5b5, "}"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_BRACKET_OPEN(this, jr_literal(&jls_3997668c1241, "["))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_BRACKET_CLOSE(this, jr_literal(&jls_e676ed27d404, "]"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_DASH(this, jr_literal(&jls_aaaff090d801, "-"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_PERCENT(this, jr_literal(&jls_3d5e1d9c067a, "%"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_AMPERSAND(this, jr_literal(&jls_d80b4d92f172, "&"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_FORWARD_SLASH(this, jr_literal(&jls_bc35ab27cca2, "/"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_BACK_SLASH(this, jr_literal(&jls_6ed588b9846e, "\\"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_QUESTION(this, jr_literal(&jls_949e7ddfebb3, "?"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_QUOTE(this, jr_literal(&jls_d4c5d6370ac6, "\""))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_QUOTE_END(this, jr_literal(&jls_4cc204960416, "\","))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_COMMENT(this, jr_literal(&jls_72d16f9823e7, "//"))
    if (jexc != 0) {
        return 0
    }
    CommonSeps__uset_INDENT(this, jr_literal(&jls_c94eba90869c, "    "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CommonSeps__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CommonSeps__initFields(this)
    return 0
}
func CommonSeps__new_0() int64 {
    CommonSeps__clinit()
    var this int64 = jnew(jcid_CommonSeps, jsize_CommonSeps)
    _ = this
    CommonSeps__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CommonSeps__s_getInstance_0() int64 {
    CommonSeps__clinit()
        return CommonSeps__sget_instance()
    return 0
    return 0
}
var jls_054a38452a08 int64 = 0
var jls_23b60981aab9 int64 = 0
var jls_5092420e388b int64 = 0
var jls_fcc3d7489d15 int64 = 0
var jls_de2fce482459 int64 = 0
var jls_5d70ad090a95 int64 = 0
var jls_9d9b854aaf42 int64 = 0
var jls_25d24bba75a0 int64 = 0
var jls_7b0f3af98374 int64 = 0
var jls_ba7404b76eea int64 = 0
var jls_8cc2730ce597 int64 = 0
var jls_8e97829ad5b5 int64 = 0
var jls_3997668c1241 int64 = 0
var jls_e676ed27d404 int64 = 0
var jls_aaaff090d801 int64 = 0
var jls_3d5e1d9c067a int64 = 0
var jls_d80b4d92f172 int64 = 0
var jls_bc35ab27cca2 int64 = 0
var jls_6ed588b9846e int64 = 0
var jls_949e7ddfebb3 int64 = 0
var jls_d4c5d6370ac6 int64 = 0
var jls_4cc204960416 int64 = 0
var jls_72d16f9823e7 int64 = 0
var jls_c94eba90869c int64 = 0

