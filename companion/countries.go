package main

import (
	"strings"
	"sync"
)

// Countries for the pilot passport (passport.go): ISO 3166 alpha-3 (what
// X-Plane's apt.dat 1302 country rows mostly hold) -> alpha-2 (for the
// flag), continent and English name.

// CountryInfo is one country.
type CountryInfo struct {
	ISO3      string `json:"iso3"`
	ISO2      string `json:"iso2"`
	Continent string `json:"continent"` // AF, AN, AS, EU, NA, OC, SA
	Name      string `json:"name"`
}

const countryTable = `
AFG AF AS Afghanistan
ALA AX EU Åland Islands
ALB AL EU Albania
DZA DZ AF Algeria
ASM AS OC American Samoa
AND AD EU Andorra
AGO AO AF Angola
AIA AI NA Anguilla
ATA AQ AN Antarctica
ATG AG NA Antigua and Barbuda
ARG AR SA Argentina
ARM AM AS Armenia
ABW AW NA Aruba
AUS AU OC Australia
AUT AT EU Austria
AZE AZ AS Azerbaijan
BHS BS NA Bahamas
BHR BH AS Bahrain
BGD BD AS Bangladesh
BRB BB NA Barbados
BLR BY EU Belarus
BEL BE EU Belgium
BLZ BZ NA Belize
BEN BJ AF Benin
BMU BM NA Bermuda
BTN BT AS Bhutan
BOL BO SA Bolivia
BES BQ NA Caribbean Netherlands
BIH BA EU Bosnia and Herzegovina
BWA BW AF Botswana
BRA BR SA Brazil
IOT IO AS British Indian Ocean Territory
VGB VG NA British Virgin Islands
BRN BN AS Brunei
BGR BG EU Bulgaria
BFA BF AF Burkina Faso
BDI BI AF Burundi
CPV CV AF Cape Verde
KHM KH AS Cambodia
CMR CM AF Cameroon
CAN CA NA Canada
CYM KY NA Cayman Islands
CAF CF AF Central African Republic
TCD TD AF Chad
CHL CL SA Chile
CHN CN AS China
CXR CX AS Christmas Island
CCK CC AS Cocos (Keeling) Islands
COL CO SA Colombia
COM KM AF Comoros
COG CG AF Congo
COD CD AF DR Congo
COK CK OC Cook Islands
CRI CR NA Costa Rica
CIV CI AF Côte d'Ivoire
HRV HR EU Croatia
CUB CU NA Cuba
CUW CW NA Curaçao
CYP CY EU Cyprus
CZE CZ EU Czechia
DNK DK EU Denmark
DJI DJ AF Djibouti
DMA DM NA Dominica
DOM DO NA Dominican Republic
ECU EC SA Ecuador
EGY EG AF Egypt
SLV SV NA El Salvador
GNQ GQ AF Equatorial Guinea
ERI ER AF Eritrea
EST EE EU Estonia
SWZ SZ AF Eswatini
ETH ET AF Ethiopia
FLK FK SA Falkland Islands
FRO FO EU Faroe Islands
FJI FJ OC Fiji
FIN FI EU Finland
FRA FR EU France
GUF GF SA French Guiana
PYF PF OC French Polynesia
ATF TF AN French Southern Territories
GAB GA AF Gabon
GMB GM AF Gambia
GEO GE AS Georgia
DEU DE EU Germany
GHA GH AF Ghana
GIB GI EU Gibraltar
GRC GR EU Greece
GRL GL NA Greenland
GRD GD NA Grenada
GLP GP NA Guadeloupe
GUM GU OC Guam
GTM GT NA Guatemala
GGY GG EU Guernsey
GIN GN AF Guinea
GNB GW AF Guinea-Bissau
GUY GY SA Guyana
HTI HT NA Haiti
HND HN NA Honduras
HKG HK AS Hong Kong
HUN HU EU Hungary
ISL IS EU Iceland
IND IN AS India
IDN ID AS Indonesia
IRN IR AS Iran
IRQ IQ AS Iraq
IRL IE EU Ireland
IMN IM EU Isle of Man
ISR IL AS Israel
ITA IT EU Italy
JAM JM NA Jamaica
JPN JP AS Japan
JEY JE EU Jersey
JOR JO AS Jordan
KAZ KZ AS Kazakhstan
KEN KE AF Kenya
KIR KI OC Kiribati
PRK KP AS North Korea
KOR KR AS South Korea
XKX XK EU Kosovo
KWT KW AS Kuwait
KGZ KG AS Kyrgyzstan
LAO LA AS Laos
LVA LV EU Latvia
LBN LB AS Lebanon
LSO LS AF Lesotho
LBR LR AF Liberia
LBY LY AF Libya
LIE LI EU Liechtenstein
LTU LT EU Lithuania
LUX LU EU Luxembourg
MAC MO AS Macao
MDG MG AF Madagascar
MWI MW AF Malawi
MYS MY AS Malaysia
MDV MV AS Maldives
MLI ML AF Mali
MLT MT EU Malta
MHL MH OC Marshall Islands
MTQ MQ NA Martinique
MRT MR AF Mauritania
MUS MU AF Mauritius
MYT YT AF Mayotte
MEX MX NA Mexico
FSM FM OC Micronesia
MDA MD EU Moldova
MCO MC EU Monaco
MNG MN AS Mongolia
MNE ME EU Montenegro
MSR MS NA Montserrat
MAR MA AF Morocco
MOZ MZ AF Mozambique
MMR MM AS Myanmar
NAM NA AF Namibia
NRU NR OC Nauru
NPL NP AS Nepal
NLD NL EU Netherlands
NCL NC OC New Caledonia
NZL NZ OC New Zealand
NIC NI NA Nicaragua
NER NE AF Niger
NGA NG AF Nigeria
NIU NU OC Niue
NFK NF OC Norfolk Island
MKD MK EU North Macedonia
MNP MP OC Northern Mariana Islands
NOR NO EU Norway
OMN OM AS Oman
PAK PK AS Pakistan
PLW PW OC Palau
PSE PS AS Palestine
PAN PA NA Panama
PNG PG OC Papua New Guinea
PRY PY SA Paraguay
PER PE SA Peru
PHL PH AS Philippines
POL PL EU Poland
PRT PT EU Portugal
PRI PR NA Puerto Rico
QAT QA AS Qatar
REU RE AF Réunion
ROU RO EU Romania
RUS RU EU Russia
RWA RW AF Rwanda
BLM BL NA Saint Barthélemy
SHN SH AF Saint Helena
KNA KN NA Saint Kitts and Nevis
LCA LC NA Saint Lucia
MAF MF NA Saint Martin
SPM PM NA Saint Pierre and Miquelon
VCT VC NA Saint Vincent and the Grenadines
WSM WS OC Samoa
SMR SM EU San Marino
STP ST AF São Tomé and Príncipe
SAU SA AS Saudi Arabia
SEN SN AF Senegal
SRB RS EU Serbia
SYC SC AF Seychelles
SLE SL AF Sierra Leone
SGP SG AS Singapore
SXM SX NA Sint Maarten
SVK SK EU Slovakia
SVN SI EU Slovenia
SLB SB OC Solomon Islands
SOM SO AF Somalia
ZAF ZA AF South Africa
SSD SS AF South Sudan
ESP ES EU Spain
LKA LK AS Sri Lanka
SDN SD AF Sudan
SUR SR SA Suriname
SJM SJ EU Svalbard and Jan Mayen
SWE SE EU Sweden
CHE CH EU Switzerland
SYR SY AS Syria
TWN TW AS Taiwan
TJK TJ AS Tajikistan
TZA TZ AF Tanzania
THA TH AS Thailand
TLS TL AS Timor-Leste
TGO TG AF Togo
TON TO OC Tonga
TTO TT NA Trinidad and Tobago
TUN TN AF Tunisia
TUR TR AS Turkey
TKM TM AS Turkmenistan
TCA TC NA Turks and Caicos Islands
TUV TV OC Tuvalu
UGA UG AF Uganda
UKR UA EU Ukraine
ARE AE AS United Arab Emirates
GBR GB EU United Kingdom
USA US NA United States
UMI UM OC US Minor Outlying Islands
VIR VI NA US Virgin Islands
URY UY SA Uruguay
UZB UZ AS Uzbekistan
VUT VU OC Vanuatu
VAT VA EU Vatican City
VEN VE SA Venezuela
VNM VN AS Vietnam
WLF WF OC Wallis and Futuna
ESH EH AF Western Sahara
YEM YE AS Yemen
ZMB ZM AF Zambia
ZWE ZW AF Zimbabwe
`

var (
	countriesOnce sync.Once
	countries     map[string]CountryInfo
)

// countryByISO3 looks a country up by its alpha-3 code.
func countryByISO3(iso3 string) (CountryInfo, bool) {
	countriesOnce.Do(func() {
		countries = map[string]CountryInfo{}
		for _, line := range strings.Split(countryTable, "\n") {
			f := strings.SplitN(strings.TrimSpace(line), " ", 4)
			if len(f) == 4 {
				countries[f[0]] = CountryInfo{ISO3: f[0], ISO2: f[1], Continent: f[2], Name: f[3]}
			}
		}
	})
	c, ok := countries[strings.ToUpper(strings.TrimSpace(iso3))]
	return c, ok
}

// continentNames for the passport page.
var continentNames = map[string]string{"AF": "Africa", "AN": "Antarctica", "AS": "Asia", "EU": "Europe", "NA": "North America", "OC": "Oceania", "SA": "South America"}
