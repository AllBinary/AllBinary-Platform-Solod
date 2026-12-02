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
// jclass RemoteHighScoresProcessor extends Object implements RemoteHighScoresProcessorInterface
// jfield RemoteHighScoresProcessor logUtil commonStrings noCrypt
var RemoteHighScoresProcessor__sinit int64 = 0
func RemoteHighScoresProcessor__clinit() int64 {
	if (RemoteHighScoresProcessor__sinit != 0) {
		return 0
	}
	RemoteHighScoresProcessor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RemoteHighScoresProcessor__initFields(this int64) int64 {
	RemoteHighScoresProcessor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresProcessor__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresProcessor__uset_noCrypt(this, NoCrypt__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RemoteHighScoresProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresProcessor__initFields(this)
	return 0
	return 0
}
func RemoteHighScoresProcessor__new_0() int64 {
	RemoteHighScoresProcessor__clinit()
	var this int64 = jnew(jcid_RemoteHighScoresProcessor, jsize_RemoteHighScoresProcessor)
	_ = this
	RemoteHighScoresProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RemoteHighScoresProcessor__m_process_3__pOOO(this int64, p_remoteHighScores int64, p_abeClientInformation int64, p_gameInfo int64) int64 {
	var l_remoteHighScores int64 = p_remoteHighScores
	_ = l_remoteHighScores
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_gameInfo int64 = p_gameInfo
	_ = l_gameInfo
	jm_putF_3__hSOS(RemoteHighScoresProcessor__uget_logUtil(this), jr_literal(&jls_0523aa057895, "Begin Remote HighScores Retrieval"), this, jgetf_PROCESS(RemoteHighScoresProcessor__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_gameInfoData int64 = GameInfoData__s_getInstance_0()
	_ = l_gameInfoData
	if (jexc != 0) {
		return 0
	}
	var l_hashtable int64 = jm_toHashtable_0(l_abeClientInformation)
	_ = l_hashtable
	if (jexc != 0) {
		return 0
	}
	jm_putAll_2__hUO(HashtableUtil__s_getInstance_0(), jm_toHashtable_0(l_gameInfo), l_hashtable)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashtable, jgetf_SOFTWARE_INFORMATION(l_gameInfoData), jm_toString_0(jm_getSoftwareInformation_0(l_remoteHighScores)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashtable, jgetf_ASCENDING(l_remoteHighScores), jm_toString_0(jm_getAscending_0(l_remoteHighScores)))
	if (jexc != 0) {
		return 0
	}
	var l_displayInfoSingleton int64 = DisplayInfoSingleton__s_getInstance_0()
	_ = l_displayInfoSingleton
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hUS(l_hashtable, jgetf_ORIENTATION(l_displayInfoSingleton), jm_toStringb_1__hZ(BooleanFactory__s_getInstance_0(), jm_isPortrait_0(l_displayInfoSingleton)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashtable, jgetf_GAME_CONFIGURATION(RemoteHighScoresData__s_getInstance_0()), jm_toString_0(GameConfigurationCentral__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	if jt(XmlRpcAbeClient__sget_isOnline()) {
		var l_resultHashtable int64 = jm_get_2__hOO(XmlRpcRemoteHighScoresClient__new_3(l_abeClientInformation, jr_literal(&jls_2fe30497fc17, "highscoresservicessl.php"), jr_literal(&jls_5662255df747, "HighScoresService.process")), l_hashtable, RemoteHighScoresProcessor__uget_noCrypt(this))
		_ = l_resultHashtable
		if (jexc != 0) {
			return 0
		}
		jm_update_1__hO(l_remoteHighScores, l_resultHashtable)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_0523aa057895 int64 = 0
var jls_2fe30497fc17 int64 = 0
var jls_5662255df747 int64 = 0

