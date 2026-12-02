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
// jpackage org.allbinary.game.score.remote
// jclass RemoteHighScores extends HighScores
// jfield RemoteHighScores logUtil enumerationUtil abeClientInformation softwareInformation ascending ASCENDING
var RemoteHighScores__sinit int64 = 0
var RemoteHighScores__sv_hashTable int64 = 0
func RemoteHighScores__sget_hashTable() int64 {
	RemoteHighScores__clinit()
	return RemoteHighScores__sv_hashTable
	return 0
}
func RemoteHighScores__sset_hashTable(v int64) int64 {
	RemoteHighScores__clinit()
	RemoteHighScores__sv_hashTable = v
	return v
	return 0
}
func RemoteHighScores__clinit() int64 {
	if (RemoteHighScores__sinit != 0) {
		return 0
	}
	RemoteHighScores__sinit = 1
	HighScores__clinit()
	RemoteHighScores__sv_hashTable = jm_createHashtable_0(StdUtil__s_getInstance_0())
	return 0
	return 0
}
func RemoteHighScores__initFields(this int64) int64 {
	RemoteHighScores__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RemoteHighScores__uset_enumerationUtil(this, EnumerationUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RemoteHighScores__uset_ASCENDING(this, jr_literal(&jls_806a2b6d595b, "ASCENDING"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RemoteHighScores__init_7(this int64, p_abeClientInformation int64, p_softwareInformation int64, p_gameInfo int64, p_heading int64, p_columnTwoHeading int64, p_ascending int64, p_preload int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_softwareInformation int64 = p_softwareInformation
	_ = l_softwareInformation
	var l_gameInfo int64 = p_gameInfo
	_ = l_gameInfo
	var l_heading int64 = p_heading
	_ = l_heading
	var l_columnTwoHeading int64 = p_columnTwoHeading
	_ = l_columnTwoHeading
	var l_ascending int64 = p_ascending
	_ = l_ascending
	var l_preload int64 = p_preload
	_ = l_preload
	HighScores__init_3(this, jm_toString_0(l_gameInfo), l_heading, l_columnTwoHeading)
	if (jexc != 0) {
		return 0
	}
	RemoteHighScores__initFields(this)
	RemoteHighScores__uset_abeClientInformation(this, l_abeClientInformation)
	RemoteHighScores__uset_softwareInformation(this, l_softwareInformation)
	jm_setAscending_1__hO(this, l_ascending)
	if (jexc != 0) {
		return 0
	}
	if jt(l_preload) {
		jm_process_3__hOOO(RemoteHighScoresProcessorFactory__s_getInstance_0(), this, RemoteHighScores__uget_abeClientInformation(this), l_gameInfo)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func RemoteHighScores__new_7(p_abeClientInformation int64, p_softwareInformation int64, p_gameInfo int64, p_heading int64, p_columnTwoHeading int64, p_ascending int64, p_preload int64) int64 {
	RemoteHighScores__clinit()
	var this int64 = jnew(jcid_RemoteHighScores, jsize_RemoteHighScores)
	_ = this
	RemoteHighScores__init_7(this, p_abeClientInformation, p_softwareInformation, p_gameInfo, p_heading, p_columnTwoHeading, p_ascending, p_preload)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RemoteHighScores__s_getInstance_6__pOOOSSO(p_abeClientInformation int64, p_softwareInformation int64, p_gameInfo int64, p_heading int64, p_columnTwoHeading int64, p_isAscending int64) int64 {
	RemoteHighScores__clinit()
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_softwareInformation int64 = p_softwareInformation
	_ = l_softwareInformation
	var l_gameInfo int64 = p_gameInfo
	_ = l_gameInfo
	var l_heading int64 = p_heading
	_ = l_heading
	var l_columnTwoHeading int64 = p_columnTwoHeading
	_ = l_columnTwoHeading
	var l_isAscending int64 = p_isAscending
	_ = l_isAscending
	return RemoteHighScores__s_getInstancePreload_7__hOOOSSOZ(l_abeClientInformation, l_softwareInformation, l_gameInfo, l_heading, l_columnTwoHeading, l_isAscending, 1)
	return 0
	return 0
}
func RemoteHighScores__s_getInstancePreload_7__pOOOSSOZ(p_abeClientInformation int64, p_softwareInformation int64, p_gameInfo int64, p_heading int64, p_columnTwoHeading int64, p_isAscending int64, p_preload int64) int64 {
	RemoteHighScores__clinit()
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_softwareInformation int64 = p_softwareInformation
	_ = l_softwareInformation
	var l_gameInfo int64 = p_gameInfo
	_ = l_gameInfo
	var l_heading int64 = p_heading
	_ = l_heading
	var l_columnTwoHeading int64 = p_columnTwoHeading
	_ = l_columnTwoHeading
	var l_isAscending int64 = p_isAscending
	_ = l_isAscending
	var l_preload int64 = p_preload
	_ = l_preload
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		var l_highScores int64 = jm_get_1__hO(RemoteHighScores__sget_hashTable(), l_gameInfo)
		_ = l_highScores
		if (jexc != 0) {
			break
		}
		if jt(jb((l_highScores == 0))) {
			l_highScores = RemoteHighScores__new_7(l_abeClientInformation, l_softwareInformation, l_gameInfo, l_heading, l_columnTwoHeading, l_isAscending, l_preload)
			if (jexc != 0) {
				break
			}
			jm_put_2__hOO(RemoteHighScores__sget_hashTable(), l_gameInfo, l_highScores)
			if (jexc != 0) {
				break
			}
		}
		return l_highScores
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSUSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), RemoteErrorHighScoresSingletonFactory__s_getInstance_0(), jgetf_GET_INSTANCE(l_commonStrings), l_e)
		if (jexc != 0) {
			return 0
		}
		return RemoteErrorHighScoresSingletonFactory__s_getInstance_0()
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RemoteHighScores__m_addHighScore_1__pO(this int64, p_newHighScore int64) int64 {
	var l_newHighScore int64 = p_newHighScore
	_ = l_newHighScore
	jm_process_3__hOOO(RemoteHighScoresSubmissionProcessorFactory__s_getInstance_0(), this, RemoteHighScores__uget_abeClientInformation(this), l_newHighScore)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RemoteHighScores__m_update_1__pO(this int64, p_hashtable int64) int64 {
	var l_hashtable int64 = p_hashtable
	_ = l_hashtable
	jm_clear_0(jm_getList_0(this))
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_get_1__hO(l_hashtable, jgetf_HIGH_SCORES(RemoteHighScoresData__s_getInstance_0()))
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_vector != 0))) {
		var l_size int64 = jm_size_0(l_vector)
		_ = l_size
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N72817 bool = true
			_ = jfirst_N72817
			for {
				if (!jfirst_N72817) {
					l_index = ji((l_index + 1))
				}
				jfirst_N72817 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_highScoreVector int64 = jm_get_1__hI(l_vector, l_index)
				_ = l_highScoreVector
				if (jexc != 0) {
					break
				}
				var l_displayName int64 = jm_get_1__hI(l_highScoreVector, 0)
				_ = l_displayName
				if (jexc != 0) {
					break
				}
				var l_score int64 = jm_get_1__hI(l_highScoreVector, 1)
				_ = l_score
				if (jexc != 0) {
					break
				}
				var l_longScore int64 = Long__s_parseLong_1__hS(l_score)
				_ = l_longScore
				if (jexc != 0) {
					break
				}
				var l_highScore int64 = HighScore__new_4(((-1)), l_displayName, 0, l_longScore)
				_ = l_highScore
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(jm_getList_0(this), l_highScore)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		var l_NEXT_ELEMENT int64 = jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_NEXT(CommonLabels__s_getInstance_0())), jr_literal(&jls_e9af583607b2, "Element: ")))
		_ = l_NEXT_ELEMENT
		if (jexc != 0) {
			return 0
		}
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		var l_enumeration int64 = jm_elements_0(l_hashtable)
		_ = l_enumeration
		if (jexc != 0) {
			return 0
		}
		var l_nextElement int64 = 0
		_ = l_nextElement
		for jt(jm_hasMoreElements_1__hO(RemoteHighScores__uget_enumerationUtil(this), l_enumeration)) {
			l_nextElement = jm_nextElement_1__hO(RemoteHighScores__uget_enumerationUtil(this), l_enumeration)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(RemoteHighScores__uget_logUtil(this), jr_concat(l_NEXT_ELEMENT, jr_strOf(l_nextElement)), this, jgetf_PROCESS(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func RemoteHighScores__m_setAscending_1__pO(this int64, p_ascending int64) int64 {
	var l_ascending int64 = p_ascending
	_ = l_ascending
	RemoteHighScores__uset_ascending(this, l_ascending)
	return 0
	return 0
}
func RemoteHighScores__m_getAscending_0(this int64) int64 {
	return RemoteHighScores__uget_ascending(this)
	return 0
	return 0
}
func RemoteHighScores__m_getSoftwareInformation_0(this int64) int64 {
	return RemoteHighScores__uget_softwareInformation(this)
	return 0
	return 0
}
var jls_806a2b6d595b int64 = 0
var jls_e9af583607b2 int64 = 0

