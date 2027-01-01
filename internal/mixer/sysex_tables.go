// SPDX-License-Identifier: GPL-3.0-only

// Code generated from the FLOW 8 SysEx layout in abelroes/flow-8-midi; DO NOT EDIT.

package mixer

var channelGains = []floatParam{
	{msbOff: 0x0739, dataOffs: [4]int{0x0736, 0x073A, 0x073B, 0x073C}, bitIndices: [4]uint8{4, 0, 1, 2}},
	{msbOff: 0x077A, dataOffs: [4]int{0x077B, 0x077C, 0x077D, 0x077E}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x07BD, dataOffs: [4]int{0x07BB, 0x07BC, 0x07BE, 0x07BF}, bitIndices: [4]uint8{3, 2, 0, 1}},
	{msbOff: 0x07FD, dataOffs: [4]int{0x07FA, 0x07FE, 0x07FF, 0x0800}, bitIndices: [4]uint8{4, 0, 1, 2}},
	{msbOff: 0x083E, dataOffs: [4]int{0x083F, 0x0840, 0x0841, 0x0842}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x0881, dataOffs: [4]int{0x087F, 0x0880, 0x0882, 0x0883}, bitIndices: [4]uint8{3, 2, 0, 1}},
	{msbOff: 0x08C1, dataOffs: [4]int{0x08BE, 0x08C2, 0x08C3, 0x08C4}, bitIndices: [4]uint8{4, 0, 1, 2}},
}

var channelPans = []floatParam{
	{msbOff: 0x0506, dataOffs: [4]int{0x0501, 0x0502, 0x0503, 0x0508}, bitIndices: [4]uint8{6, 5, 4, 1}},
	{msbOff: 0x0506, dataOffs: [4]int{0x0504, 0x0505, 0x0507, 0x050C}, bitIndices: [4]uint8{3, 2, 0, 5}},
	{msbOff: 0x050C, dataOffs: [4]int{0x050A, 0x050B, 0x050D, 0x0511}, bitIndices: [4]uint8{3, 2, 0, 4}},
	{msbOff: 0x0514, dataOffs: [4]int{0x050F, 0x0510, 0x0511, 0x0516}, bitIndices: [4]uint8{6, 5, 4, 1}},
	{msbOff: 0x0514, dataOffs: [4]int{0x0512, 0x0513, 0x0515, 0x051A}, bitIndices: [4]uint8{3, 2, 0, 5}},
	{msbOff: 0x051A, dataOffs: [4]int{0x0518, 0x0519, 0x051B, 0x051F}, bitIndices: [4]uint8{3, 2, 0, 4}},
	{msbOff: 0x0522, dataOffs: [4]int{0x051D, 0x051E, 0x051F, 0x0524}, bitIndices: [4]uint8{6, 5, 4, 1}},
}

var channelCompressors = []floatParam{
	{msbOff: 0x073D, dataOffs: [4]int{0x073E, 0x073F, 0x0740, 0x0741}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x077C, dataOffs: [4]int{0x077F, 0x0780, 0x0781, 0x0782}, bitIndices: [4]uint8{2, 3, 4, 5}},
	{msbOff: 0x07C0, dataOffs: [4]int{0x07C1, 0x07C2, 0x07C3, 0x07C4}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x0801, dataOffs: [4]int{0x0802, 0x0803, 0x0804, 0x0805}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x0840, dataOffs: [4]int{0x0843, 0x0844, 0x0845, 0x0846}, bitIndices: [4]uint8{2, 3, 4, 5}},
	{msbOff: 0x0884, dataOffs: [4]int{0x0885, 0x0886, 0x0887, 0x0888}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x0884, dataOffs: [4]int{0x0885, 0x0886, 0x0887, 0x0888}, bitIndices: [4]uint8{0, 1, 2, 3}},
}

var channelEqLow = []floatParam{
	{msbOff: 0x0744, dataOffs: [4]int{0x0742, 0x0743, 0x0749, 0x074A}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x078A, dataOffs: [4]int{0x0785, 0x0786, 0x078B, 0x078C}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x07C9, dataOffs: [4]int{0x07C5, 0x07C6, 0x07CC, 0x07CD}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0808, dataOffs: [4]int{0x0806, 0x0807, 0x080D, 0x080E}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x084E, dataOffs: [4]int{0x0849, 0x084A, 0x084F, 0x0850}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x088D, dataOffs: [4]int{0x0889, 0x088A, 0x0890, 0x0891}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x08CC, dataOffs: [4]int{0x08CA, 0x08CB, 0x08D1, 0x08D2}, bitIndices: [4]uint8{3, 2, 4, 5}},
}

var channelEqLowMid = []floatParam{
	{msbOff: 0x074B, dataOffs: [4]int{0x0747, 0x0748, 0x074E, 0x074F}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x078A, dataOffs: [4]int{0x0788, 0x0789, 0x078F, 0x0790}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x07D0, dataOffs: [4]int{0x07CB, 0x07CC, 0x07D1, 0x07D2}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x080F, dataOffs: [4]int{0x080B, 0x080C, 0x0812, 0x0813}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x084E, dataOffs: [4]int{0x084C, 0x084D, 0x0853, 0x0854}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0894, dataOffs: [4]int{0x088F, 0x0890, 0x0895, 0x0896}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x08D3, dataOffs: [4]int{0x08CF, 0x08D0, 0x08D6, 0x08D7}, bitIndices: [4]uint8{5, 4, 2, 3}},
}

var channelEqHiMid = []floatParam{
	{msbOff: 0x0752, dataOffs: [4]int{0x074D, 0x074E, 0x0753, 0x0754}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0791, dataOffs: [4]int{0x078D, 0x078E, 0x0794, 0x0795}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x07D0, dataOffs: [4]int{0x07CE, 0x07CF, 0x07D5, 0x07D6}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0816, dataOffs: [4]int{0x0811, 0x0812, 0x0817, 0x0818}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0855, dataOffs: [4]int{0x0851, 0x0852, 0x0858, 0x0859}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0894, dataOffs: [4]int{0x0892, 0x0893, 0x0899, 0x089A}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x08DA, dataOffs: [4]int{0x08D5, 0x08D6, 0x08DB, 0x08DC}, bitIndices: [4]uint8{6, 5, 0, 1}},
}

var channelEqHi = []floatParam{
	{msbOff: 0x0752, dataOffs: [4]int{0x0750, 0x0751, 0x0757, 0x0758}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0798, dataOffs: [4]int{0x0793, 0x0794, 0x0799, 0x079A}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x07D7, dataOffs: [4]int{0x07D3, 0x07D4, 0x07DA, 0x07DB}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0816, dataOffs: [4]int{0x0814, 0x0815, 0x081B, 0x081C}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x085C, dataOffs: [4]int{0x0857, 0x0858, 0x085D, 0x085E}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x089B, dataOffs: [4]int{0x0897, 0x0898, 0x089E, 0x089F}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x08DA, dataOffs: [4]int{0x08D8, 0x08D9, 0x08DF, 0x08E0}, bitIndices: [4]uint8{3, 2, 4, 5}},
}

var busBalances = []floatParam{
	{msbOff: 0x054C, dataOffs: [4]int{0x0547, 0x0548, 0x0549, 0x054E}, bitIndices: [4]uint8{6, 5, 4, 1}},
	{msbOff: 0x0530, dataOffs: [4]int{0x052E, 0x052F, 0x0531, 0x0536}, bitIndices: [4]uint8{3, 2, 0, 5}},
	{msbOff: 0x0536, dataOffs: [4]int{0x0534, 0x0535, 0x0537, 0x053B}, bitIndices: [4]uint8{3, 2, 0, 4}},
	{msbOff: 0x053E, dataOffs: [4]int{0x0539, 0x053A, 0x053B, 0x0540}, bitIndices: [4]uint8{6, 5, 4, 1}},
	{msbOff: 0x053E, dataOffs: [4]int{0x053C, 0x053D, 0x053F, 0x0544}, bitIndices: [4]uint8{3, 2, 0, 5}},
}

var busLimiters = []floatParam{
	{msbOff: 0x0B42, dataOffs: [4]int{0x0B45, 0x0B46, 0x0B47, 0x0B48}, bitIndices: [4]uint8{2, 3, 4, 5}},
	{msbOff: 0x08FD, dataOffs: [4]int{0x08FE, 0x08FF, 0x0900, 0x0901}, bitIndices: [4]uint8{0, 1, 2, 3}},
	{msbOff: 0x08FD, dataOffs: [4]int{0x08F9, 0x08FA, 0x0900, 0x0901}, bitIndices: [4]uint8{5, 4, 2, 3}},
}

var nineBand62Hz = []floatParam{
	{msbOff: 0x0B49, dataOffs: [4]int{0x0B45, 0x0B46, 0x0B4C, 0x0B4D}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0904, dataOffs: [4]int{0x08FF, 0x0900, 0x0905, 0x0906}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0904, dataOffs: [4]int{0x08FF, 0x0900, 0x0901, 0x0906}, bitIndices: [4]uint8{6, 5, 4, 1}},
	{msbOff: 0x09EB, dataOffs: [4]int{0x09E7, 0x09E8, 0x09EE, 0x09EF}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0A62, dataOffs: [4]int{0x0A5D, 0x0A5E, 0x0A63, 0x0A64}, bitIndices: [4]uint8{6, 5, 0, 1}},
}

var nineBand125Hz = []floatParam{
	{msbOff: 0x0B50, dataOffs: [4]int{0x0B4B, 0x0B4C, 0x0B51, 0x0B52}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0904, dataOffs: [4]int{0x0902, 0x0903, 0x0909, 0x090A}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0904, dataOffs: [4]int{0x0902, 0x0903, 0x0905, 0x090A}, bitIndices: [4]uint8{3, 2, 0, 5}},
	{msbOff: 0x09F2, dataOffs: [4]int{0x09ED, 0x09EE, 0x09F3, 0x09F4}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0A62, dataOffs: [4]int{0x0A60, 0x0A61, 0x0A67, 0x0A68}, bitIndices: [4]uint8{3, 2, 4, 5}},
}

var nineBand250Hz = []floatParam{
	{msbOff: 0x0B50, dataOffs: [4]int{0x0B4E, 0x0B4F, 0x0B55, 0x0B56}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x090B, dataOffs: [4]int{0x0907, 0x0908, 0x090E, 0x090F}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0909, dataOffs: [4]int{0x0907, 0x0908, 0x090B, 0x090F}, bitIndices: [4]uint8{3, 2, 1, 5}},
	{msbOff: 0x09F2, dataOffs: [4]int{0x09F0, 0x09F1, 0x09F7, 0x09F8}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0A69, dataOffs: [4]int{0x0A65, 0x0A66, 0x0A6C, 0x0A6D}, bitIndices: [4]uint8{5, 4, 2, 3}},
}

var nineBand500Hz = []floatParam{
	{msbOff: 0x0B57, dataOffs: [4]int{0x0B53, 0x0B54, 0x0B5A, 0x0B5B}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0912, dataOffs: [4]int{0x090D, 0x090E, 0x0913, 0x0914}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x090E, dataOffs: [4]int{0x090D, 0x090F, 0x0912, 0x0914}, bitIndices: [4]uint8{2, 0, 3, 5}},
	{msbOff: 0x09F9, dataOffs: [4]int{0x09F5, 0x09F6, 0x09FC, 0x09FD}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0A70, dataOffs: [4]int{0x0A6B, 0x0A6C, 0x0A71, 0x0A72}, bitIndices: [4]uint8{6, 5, 0, 1}},
}

var nineBand1Khz = []floatParam{
	{msbOff: 0x0B5E, dataOffs: [4]int{0x0B59, 0x0B5A, 0x0B5F, 0x0B60}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0912, dataOffs: [4]int{0x0910, 0x0911, 0x0917, 0x0918}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x090E, dataOffs: [4]int{0x090D, 0x090F, 0x0912, 0x0914}, bitIndices: [4]uint8{2, 0, 3, 5}},
	{msbOff: 0x0A00, dataOffs: [4]int{0x09FB, 0x09FC, 0x0A01, 0x0A02}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0A70, dataOffs: [4]int{0x0A6E, 0x0A6F, 0x0A75, 0x0A76}, bitIndices: [4]uint8{3, 2, 4, 5}},
}

var nineBand2Khz = []floatParam{
	{msbOff: 0x0B5E, dataOffs: [4]int{0x0B5C, 0x0B5D, 0x0B63, 0x0B64}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0919, dataOffs: [4]int{0x0915, 0x0916, 0x091C, 0x091D}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0917, dataOffs: [4]int{0x0915, 0x0916, 0x0919, 0x091D}, bitIndices: [4]uint8{3, 2, 1, 5}},
	{msbOff: 0x0A00, dataOffs: [4]int{0x09FE, 0x09FF, 0x0A05, 0x0A06}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0A77, dataOffs: [4]int{0x0A73, 0x0A74, 0x0A7A, 0x0A7B}, bitIndices: [4]uint8{5, 4, 2, 3}},
}

var nineBand4Khz = []floatParam{
	{msbOff: 0x0B65, dataOffs: [4]int{0x0B61, 0x0B62, 0x0B68, 0x0B69}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0920, dataOffs: [4]int{0x091B, 0x091C, 0x0921, 0x0922}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x091C, dataOffs: [4]int{0x091B, 0x091D, 0x0920, 0x0922}, bitIndices: [4]uint8{2, 0, 3, 5}},
	{msbOff: 0x0A07, dataOffs: [4]int{0x0A03, 0x0A04, 0x0A0A, 0x0A0B}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0A7E, dataOffs: [4]int{0x0A79, 0x0A7A, 0x0A7F, 0x0A80}, bitIndices: [4]uint8{6, 5, 0, 1}},
}

var nineBand8Khz = []floatParam{
	{msbOff: 0x0B6C, dataOffs: [4]int{0x0B67, 0x0B68, 0x0B6D, 0x0B6E}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0920, dataOffs: [4]int{0x091E, 0x091F, 0x0925, 0x0926}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x091C, dataOffs: [4]int{0x091B, 0x091D, 0x0920, 0x0922}, bitIndices: [4]uint8{2, 0, 3, 5}},
	{msbOff: 0x0A0E, dataOffs: [4]int{0x0A09, 0x0A0A, 0x0A0F, 0x0A10}, bitIndices: [4]uint8{6, 5, 0, 1}},
	{msbOff: 0x0A7E, dataOffs: [4]int{0x0A7C, 0x0A7D, 0x0A83, 0x0A84}, bitIndices: [4]uint8{3, 2, 4, 5}},
}

var nineBand16Khz = []floatParam{
	{msbOff: 0x0B6C, dataOffs: [4]int{0x0B6A, 0x0B6B, 0x0B71, 0x0B72}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0927, dataOffs: [4]int{0x0923, 0x0924, 0x092A, 0x092B}, bitIndices: [4]uint8{5, 4, 2, 3}},
	{msbOff: 0x0925, dataOffs: [4]int{0x0923, 0x0924, 0x0927, 0x092B}, bitIndices: [4]uint8{3, 2, 1, 5}},
	{msbOff: 0x0A0E, dataOffs: [4]int{0x0A0C, 0x0A0D, 0x0A13, 0x0A14}, bitIndices: [4]uint8{3, 2, 4, 5}},
	{msbOff: 0x0A85, dataOffs: [4]int{0x0A81, 0x0A82, 0x0A88, 0x0A89}, bitIndices: [4]uint8{5, 4, 2, 3}},
}

var channelLowCuts = []lowCutParam{
	{loOff: 0x0742, hiOff: 0x0743},
	{loOff: 0x0784, hiOff: 0x0785},
	{loOff: 0x07C5, hiOff: 0x07C6},
	{loOff: 0x0806, hiOff: 0x0807},
	{loOff: 0x0848, hiOff: 0x0849},
	{loOff: 0x0889, hiOff: 0x088A},
	{loOff: 0, hiOff: 0},
}

var channelMutes = []boolParam{
	{offset: 0x04CC, inverted: false},
	{offset: 0x04CD, inverted: false},
	{offset: 0x04CF, inverted: false},
	{offset: 0x04D0, inverted: false},
	{offset: 0x04D1, inverted: false},
	{offset: 0x04D2, inverted: false},
	{offset: 0x04D3, inverted: false},
}

var channelSolos = []boolParam{
	{offset: 0x04DF, inverted: false},
	{offset: 0x04E0, inverted: false},
	{offset: 0x04E1, inverted: false},
	{offset: 0x04E2, inverted: false},
	{offset: 0x04E4, inverted: false},
	{offset: 0x04E5, inverted: false},
	{offset: 0x04E6, inverted: false},
}

var channelPhantoms = []boolParam{
	{offset: 0x0737, inverted: false},
	{offset: 0x0778, inverted: false},
}

var fxSysex = []fxSysExLayout{
	{param1Off: 0x0BC5, param2Off: 0x0BC6, presetOff: 0x0BC9},
	{param1Off: 0x0BCD, param2Off: 0x0BCF, presetOff: 0x0BD1},
}
