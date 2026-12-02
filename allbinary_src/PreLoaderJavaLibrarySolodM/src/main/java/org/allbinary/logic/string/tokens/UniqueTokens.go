//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.string.tokens
// jclass UniqueTokens extends Object
// jfield UniqueTokens specialCharacters
var UniqueTokens__sinit int64 = 0
func UniqueTokens__clinit() int64 {
	if (UniqueTokens__sinit != 0) {
		return 0
	}
	UniqueTokens__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UniqueTokens__initFields(this int64) int64 {
	UniqueTokens__uset_specialCharacters(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueTokens__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UniqueTokens__initFields(this)
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_2ea220c617fe, "!"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_426bfa3d108c, "@"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jgetf_POUND(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_a705f61ec6c5, "$"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_3d5e1d9c067a, "%"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_c5e1d5938660, "^"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jgetf_AMPERSAND(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jgetf_STAR(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_7b0f3af98374, "("))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_ba7404b76eea, ")"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_aaaff090d801, "-"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_25d24bba75a0, "_"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_cd8cecbd607d, "+"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_5092420e388b, "="))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_6ed588b9846e, "\\"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_6e4c7c8a2adc, "|"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_de2fce482459, ","))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_ac7326fd75cb, "<"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_949e7ddfebb3, "?"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_bc35ab27cca2, "/"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_9c2e1e15531d, "~"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(UniqueTokens__uget_specialCharacters(this), jr_literal(&jls_1c2ada12532e, "`"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueTokens__new_0() int64 {
	UniqueTokens__clinit()
	var this int64 = jnew(jcid_UniqueTokens, jsize_UniqueTokens)
	_ = this
	UniqueTokens__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UniqueTokens__m_getWhithoutDashesAndSkipNumberOnlyTokens_1__pO(this int64, p_stringVector int64) int64 {
	var l_stringVector int64 = p_stringVector
	_ = l_stringVector
	for {
		var l_hashSet int64 = HashSet__new_0()
		_ = l_hashSet
		if (jexc != 0) {
			break
		}
		var l_index int64 = 0
		_ = l_index
		var l_commonSeps int64 = CommonSeps__s_getInstance_0()
		_ = l_commonSeps
		if (jexc != 0) {
			break
		}
		for jt(jb((l_index < jm_size_0(l_stringVector)))) {
			var l_keywords int64 = jm_get_1__hI(l_stringVector, l_index)
			_ = l_keywords
			if (jexc != 0) {
				break
			}
			var l_tokenizer int64 = Tokenizer__new_1(jgetf_COMMA(l_commonSeps))
			_ = l_tokenizer
			if (jexc != 0) {
				break
			}
			var l_keywordVector int64 = jm_getTokensFromString_2__hSO(l_tokenizer, l_keywords, BasicArrayListD__new_0())
			_ = l_keywordVector
			if (jexc != 0) {
				break
			}
			{
				var l_forIndex int64 = 0
				_ = l_forIndex
				var jfirst_N68815 bool = true
				_ = jfirst_N68815
				for {
					if (!jfirst_N68815) {
						l_forIndex = ji((l_forIndex + 1))
					}
					jfirst_N68815 = false
					if (!jt(jb((l_forIndex < jm_size_0(l_keywordVector))))) {
						break
					}
					var l_cleanString int64 = jm_get_1__hI(l_keywordVector, l_forIndex)
					_ = l_cleanString
					if (jexc != 0) {
						break
					}
					l_cleanString = jm_trim_0(l_cleanString)
					if (jexc != 0) {
						break
					}
					if jt(jb((String__m_indexOfChar_1(l_cleanString, 45) != ((-1))))) {
						l_cleanString = jm_all_1__hS(Replace__new_2(jr_literal(&jls_aaaff090d801, "-"), jgetf_SPACE(l_commonSeps)), l_cleanString)
						if (jexc != 0) {
							break
						}
					}
					jm_add_1__hS(l_hashSet, l_cleanString)
					if (jexc != 0) {
						break
					}
					if jt(jb((String__m_indexOfChar_1(l_cleanString, 32) != ((-1))))) {
						var l_spaceTokenizer int64 = Tokenizer__new_1(jgetf_SPACE(l_commonSeps))
						_ = l_spaceTokenizer
						if (jexc != 0) {
							break
						}
						var l_subKeywordVector int64 = jm_getTokensFromString_2__hSO(l_spaceTokenizer, l_cleanString, BasicArrayListD__new_0())
						_ = l_subKeywordVector
						if (jexc != 0) {
							break
						}
						{
							var l_spaceIndex int64 = 0
							_ = l_spaceIndex
							var jfirst_N69234 bool = true
							_ = jfirst_N69234
							for {
								if (!jfirst_N69234) {
									l_spaceIndex = ji((l_spaceIndex + 1))
								}
								jfirst_N69234 = false
								if (!jt(jb((l_spaceIndex < jm_size_0(l_subKeywordVector))))) {
									break
								}
								var l_subCleanString int64 = jm_get_1__hI(l_subKeywordVector, l_spaceIndex)
								_ = l_subCleanString
								if (jexc != 0) {
									break
								}
								if jt(jb((jt(jnot(UniqueTokens__u_isSpecialCharacter_1__hS(this, l_subCleanString))) && jt(jnot(UniqueTokens__u_numberOnly_1__hS(this, l_subCleanString)))))) {
									jm_add_1__hS(l_hashSet, l_subCleanString)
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
			}
			if (jexc != 0) {
				break
			}
			l_index = ji((l_index + 1))
		}
		if (jexc != 0) {
			break
		}
		return l_hashSet
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func UniqueTokens__m_numberOnly_1__pS(this int64, p_subCleaningString int64) int64 {
	var l_subCleaningString int64 = p_subCleaningString
	_ = l_subCleaningString
	for {
		Integer__s_parseInt_1__hS(l_subCleaningString)
		if (jexc != 0) {
			break
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_NumberFormatException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UniqueTokens__m_isSpecialCharacter_1__pS(this int64, p_subCleaningString int64) int64 {
	var l_subCleaningString int64 = p_subCleaningString
	_ = l_subCleaningString
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69864 bool = true
		_ = jfirst_N69864
		for {
			if (!jfirst_N69864) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69864 = false
			if (!jt(jb((l_index < jm_size_0(UniqueTokens__uget_specialCharacters(this)))))) {
				break
			}
			if jt(jb((jm_compareTo_1__hO(l_subCleaningString, jm_get_1__hI(UniqueTokens__uget_specialCharacters(this), l_index)) == 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
var jls_2ea220c617fe int64 = 0
var jls_426bfa3d108c int64 = 0
var jls_a705f61ec6c5 int64 = 0
var jls_3d5e1d9c067a int64 = 0
var jls_c5e1d5938660 int64 = 0
var jls_7b0f3af98374 int64 = 0
var jls_ba7404b76eea int64 = 0
var jls_aaaff090d801 int64 = 0
var jls_25d24bba75a0 int64 = 0
var jls_cd8cecbd607d int64 = 0
var jls_5092420e388b int64 = 0
var jls_6ed588b9846e int64 = 0
var jls_6e4c7c8a2adc int64 = 0
var jls_de2fce482459 int64 = 0
var jls_ac7326fd75cb int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_949e7ddfebb3 int64 = 0
var jls_bc35ab27cca2 int64 = 0
var jls_9c2e1e15531d int64 = 0
var jls_1c2ada12532e int64 = 0

