#!/bin/sh
# Print presets for the macOS print dialog. Write only the named presets, not
# the whole plist: macOS rewrites the last used settings on each print.

set -eu

echo "configuring print presets"

preset="Proxy Printing"

# Write the preset into the domain of one CUPS queue. The domain carries the
# queue name, so each queue needs its own copy. Arguments: queue, settings, PPD
# paper code, paper display name, margin in points, Tioga paper name, paper name.
write_preset() {
  domain=com.apple.print.custompresets.forprinter.$1
  defaults write "$domain" "$preset" "
<dict>
	<key>com.apple.print.preset.behavior</key>
	<integer>0</integer>
	<key>com.apple.print.preset.id</key>
	<string>$preset</string>
	<key>com.apple.print.preset.settings</key>
	<dict>
$2
		<key>com.apple.print.PageToPaperMappingAllowScalingUp</key>
		<true/>
		<key>com.apple.print.PrintSettings.PMDuplexing</key>
		<integer>1</integer>
		<key>com.apple.print.preset.PaperInfo</key>
		<dict>
			<key>paperInfo</key>
			<dict>
				<key>PMPPDPaperCodeName</key>
				<string>$3</string>
				<key>PMPPDTranslationStringPaperName</key>
				<string>$4</string>
				<key>PMTiogaPaperName</key>
				<string>$6</string>
				<key>com.apple.print.PaperInfo.PMCustomPaper</key>
				<false/>
				<key>com.apple.print.PaperInfo.PMPaperName</key>
				<string>$7</string>
				<key>com.apple.print.PaperInfo.PMUnadjustedPageRect</key>
				<array>
					<integer>0</integer>
					<integer>0</integer>
					<real>$(echo "1224 - 2 * $5" | bc)</real>
					<real>$(echo "792 - 2 * $5" | bc)</real>
				</array>
				<key>com.apple.print.PaperInfo.PMUnadjustedPaperRect</key>
				<array>
					<real>-$5</real>
					<real>-$5</real>
					<real>$(echo "1224 - $5" | bc)</real>
					<real>$(echo "792 - $5" | bc)</real>
				</array>
				<key>com.apple.print.PaperInfo.ppd.PMPaperName</key>
				<string>$3</string>
				<key>com.apple.print.ticket.APIVersion</key>
				<string>01.00</string>
				<key>com.apple.print.ticket.type</key>
				<string>com.apple.print.PaperInfoTicket</string>
			</dict>
		</dict>
		<key>com.apple.print.preset.displayName</key>
		<string>$4</string>
	</dict>
</dict>"

  # The print dialog lists only the presets in this array.
  if ! defaults read "$domain" com.apple.print.customPresetsInfo 2>/dev/null |
    grep -q "PresetName = \"$preset\""; then
    defaults write "$domain" com.apple.print.customPresetsInfo -array-add \
      "<dict><key>PresetBehavior</key><integer>0</integer><key>PresetName</key><string>$preset</string></dict>"
  fi
}

# Card proxies: 11 x 17 glossy card stock, one sheet at a time from the rear
# feed, one side per pass for the hand duplex.

# The AirPrint queue (Wi-Fi) uses the IPP option names.
write_preset EPSON_ET_8550_Series '
		<key>Duplex</key>
		<string>None</string>
		<key>DuplexBindingEdge</key>
		<integer>2</integer>
		<key>InputSlot</key>
		<string>rear</string>
		<key>MediaType</key>
		<string>photographic-glossy</string>
		<key>cupsPrintQuality</key>
		<string>High</string>' Tabloid Tabloid 8.50390625 tabloid tabloid

# The USB queue uses the Epson driver, which takes numeric codes from its PPD
# and its own paper names:
# EPIJ_FdSo 0 is the rear paper feeder, EPIJ_Medi 145 is Photo Paper Glossy,
# EPIJ_Qual 307 is Best Quality and EPIJ_Size 35 is 11 x 17 in.
write_preset EPSON_ET_8550_Series_2 '
		<key>EPIJ_DSPr</key>
		<string>0</string>
		<key>EPIJ_DbSidBin</key>
		<string>0</string>
		<key>EPIJ_FdSo</key>
		<string>0</string>
		<key>EPIJ_PSrc</key>
		<string>2</string>
		<key>EPIJ_Medi</key>
		<string>145</string>
		<key>MediaType</key>
		<string>145</string>
		<key>EPIJ_Qual</key>
		<string>307</string>
		<key>EPIJ_Size</key>
		<string>35</string>
		<key>EPIJ_PageSize</key>
		<string>EPUS_B</string>
		<key>EPIJ_PageRegion</key>
		<string>EPUS_B</string>
		<key>PageSize</key>
		<string>EPUS_B</string>
		<key>com.apple.print.PageToPaperMappingMediaName</key>
		<string>EPUS_B</string>' EPUS_B "11 x 17 in" 8.4 EPUS_B "11 x 17 in"
