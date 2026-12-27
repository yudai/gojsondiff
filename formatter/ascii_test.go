package formatter_test

import (
	. "github.com/yudai/gojsondiff/formatter"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	. "github.com/yudai/gojsondiff/tests"

	diff "github.com/yudai/gojsondiff"
)

var _ = Describe("Ascii", func() {
	Describe("AsciiPrinter", func() {
		var (
			a, b map[string]interface{}
		)

		It("prints the same text changes after a delta round trip", func() {
			before := "a long enough string to generate a text patch: 0.1"
			after := "a long enough string to generate a text patch: 0.2"
			a = map[string]interface{}{"data": map[string]interface{}{"version": before}}
			b = map[string]interface{}{"data": map[string]interface{}{"version": after}}

			change := diff.New().CompareObjects(a, b)
			encoded, err := NewDeltaFormatter().Format(change)
			Expect(err).NotTo(HaveOccurred())
			decoded, err := diff.NewUnmarshaller().UnmarshalString(encoded)
			Expect(err).NotTo(HaveOccurred())

			f := NewAsciiFormatter(a, AsciiFormatterDefaultConfig)
			expected, err := f.Format(change)
			Expect(err).NotTo(HaveOccurred())
			actual, err := f.Format(decoded)
			Expect(err).NotTo(HaveOccurred())
			Expect(actual).To(Equal(expected))
			Expect(a["data"].(map[string]interface{})["version"]).To(Equal(before))
			patch := decoded.Deltas()[0].(*diff.Object).Deltas[0].(*diff.TextDiff)
			Expect(patch.OldValue).To(BeNil())
			Expect(patch.NewValue).To(BeNil())
		})

		It("Prints the given diff", func() {
			a = LoadFixture("../FIXTURES/base.json")
			b = LoadFixture("../FIXTURES/base_changed.json")

			diff := diff.New().CompareObjects(a, b)
			Expect(diff.Modified()).To(BeTrue())

			f := NewAsciiFormatter(a, AsciiFormatterDefaultConfig)
			deltaJson, err := f.Format(diff)
			Expect(err).To(BeNil())
			Expect(deltaJson).To(Equal(
				` {
   "arr": [
     "arr0",
     21,
     {
       "num": 1,
-      "str": "pek3f"
+      "str": "changed"
     },
     [
       0,
-      "1"
+      "changed"
     ]
   ],
   "bool": true,
-  "null": null,
   "num_float": 39.39,
   "num_int": 13,
   "obj": {
     "arr": [
       17,
       "str",
       {
-        "str": "eafeb"
+        "str": "changed"
       }
     ],
-    "num": 19,
     "obj": {
-      "num": 14,
+      "num": 9999,
-      "str": "efj3"
+      "str": "changed"
     },
     "str": "bcded"
+    "new": "added"
   },
   "str": "abcde"
 }
`,
			),
			)
		})

		It("Prints the given diff", func() {
			a = LoadFixture("../FIXTURES/add_delete_from.json")
			b = LoadFixture("../FIXTURES/add_delete_to.json")

			diff := diff.New().CompareObjects(a, b)
			Expect(diff.Modified()).To(BeTrue())

			f := NewAsciiFormatter(a, AsciiFormatterDefaultConfig)
			deltaJson, err := f.Format(diff)
			Expect(err).To(BeNil())
			Expect(deltaJson).To(Equal(
				` {
-  "delete": {
-    "l0a": [
-      "abcd",
-      [
-        "efcg"
-      ]
-    ],
-    "l0o": {
-      "l1o": {
-        "l2s": "efed"
-      },
-      "l1s": "abcd"
-    }
-  }
+  "add": {
+    "l0a": [
+      "abcd",
+      [
+        "efcg"
+      ]
+    ],
+    "l0o": {
+      "l1o": {
+        "l2s": "efed"
+      },
+      "l1s": "abcd"
+    }
+  }
 }
`,
			),
			)
		})
	})

})
