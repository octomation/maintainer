// Validate with cue vet -c contribution.cue contributions.toml.
// The loader also checks that the levels increase strictly.
package config

#Contribution: {
	contribution?: {
		[=~"^(19[789][0-9]|[2-9][0-9]{3})$"]: [{
			set: [#Level, ...#Level]
		}]
	}
}
#Level: int & >=1 & <=1000000

#Contribution
