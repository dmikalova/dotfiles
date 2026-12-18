#!/bin/sh
# Print presets for the macOS print dialog. Write only the named presets, not
# the whole plist: macOS rewrites the last used settings on each print.

set -eu

echo "configuring print presets"

# The domain carries the CUPS queue name. An AirPrint queue for the ET-8550
# gets this name. A USB queue gets a different name and does not see the preset.
domain=com.apple.print.custompresets.forprinter.EPSON_ET_8550_Series
preset="Proxy Printing"

# Card proxies: 11 x 17 glossy card stock, one sheet at a time from the rear
# feed, one side per pass for the hand duplex.
defaults write "$domain" "$preset" '
<dict>
	<key>com.apple.print.preset.behavior</key>
	<integer>0</integer>
	<key>com.apple.print.preset.id</key>
	<string>Proxy Printing</string>
	<key>com.apple.print.preset.settings</key>
	<dict>
		<key>Duplex</key>
		<string>None</string>
		<key>DuplexBindingEdge</key>
		<integer>2</integer>
		<key>InputSlot</key>
		<string>rear</string>
		<key>MediaType</key>
		<string>photographic-glossy</string>
		<key>com.apple.print.PageToPaperMappingAllowScalingUp</key>
		<true/>
		<key>com.apple.print.PrintSettings.PMDuplexing</key>
		<integer>1</integer>
		<key>com.apple.print.preset.PaperInfo</key>
		<dict>
			<key>paperInfo</key>
			<dict>
				<key>PMPPDPaperCodeName</key>
				<string>Tabloid</string>
				<key>PMPPDTranslationStringPaperName</key>
				<string>Tabloid</string>
				<key>PMTiogaPaperName</key>
				<string>tabloid</string>
				<key>com.apple.print.PaperInfo.PMCustomPaper</key>
				<false/>
				<key>com.apple.print.PaperInfo.PMPaperName</key>
				<string>tabloid</string>
				<key>com.apple.print.PaperInfo.PMUnadjustedPageRect</key>
				<array>
					<integer>0</integer>
					<integer>0</integer>
					<real>1206.9921875</real>
					<real>774.99219417572021</real>
				</array>
				<key>com.apple.print.PaperInfo.PMUnadjustedPaperRect</key>
				<array>
					<real>-8.50390625</real>
					<real>-8.5038995742797852</real>
					<real>1215.49609375</real>
					<real>783.49610042572021</real>
				</array>
				<key>com.apple.print.PaperInfo.ppd.PMPaperName</key>
				<string>Tabloid</string>
				<key>com.apple.print.ticket.APIVersion</key>
				<string>01.00</string>
				<key>com.apple.print.ticket.type</key>
				<string>com.apple.print.PaperInfoTicket</string>
			</dict>
		</dict>
		<key>com.apple.print.preset.displayName</key>
		<string>Tabloid</string>
		<key>cupsPrintQuality</key>
		<string>High</string>
	</dict>
</dict>'

# The print dialog lists only the presets in this array.
if ! defaults read "$domain" com.apple.print.customPresetsInfo 2>/dev/null |
  grep -q "PresetName = \"$preset\""; then
  defaults write "$domain" com.apple.print.customPresetsInfo -array-add \
    "<dict><key>PresetBehavior</key><integer>0</integer><key>PresetName</key><string>$preset</string></dict>"
fi
