# Give Source Story its own module

Source Story combines Source eligibility, Entry recency, and the reader's acknowledgment of each Source. The `sourcestory` module owns the Story selection and ordering rules and a monotonic Seen watermark per Source, keeping those responsibilities together as the feature evolves. Source provides Source metadata and eligibility inputs, and Entry supplies Entry data and issues the watermark for the loaded Source Feed through provider-owned contracts.

After displaying a Source Feed successfully, the frontend returns its watermark to Source Story. Acknowledgment covers that data snapshot, so Entries recorded after its boundary can still make the Story reappear.

The watermark is a numeric Entry sequence boundary, not a signed credential. The reader may acknowledge any nonnegative boundary up to the Source's latest sequence; proving that the server issued that exact value is not required for this personal-reader feature.
