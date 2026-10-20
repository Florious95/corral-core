package dev.agentmirror.app.conversation.surface

import kotlinx.serialization.json.*
import org.junit.Assert.*
import org.junit.Test
import java.io.File

/** Developer-owned tests using published synthetic contracts, not independent Tester fixtures. */
class DeveloperSurfaceProtocolTest {
    private fun examples(relative: String): List<JsonObject> {
        val file = listOf(File("server/docs/$relative"), File("../server/docs/$relative")).first { it.isFile }
        return Json.parseToJsonElement(file.readText()).jsonObject.getValue("fixtures").jsonArray.map { it.jsonObject }
    }
    @Test fun publishedCardExamples() {
        var accepted = 0
        var rejected = 0
        val incremental = examples("schemas/1.1/fixtures.json").filter { it["schema"]?.jsonPrimitive?.content?.contains("/v1.1/") == true }
        for (e in examples("examples/fixtures.json") + incremental) {
            val schema = e["schema"]?.jsonPrimitive?.content ?: continue
            if (!schema.contains("surface.schema.json") || !schema.substringAfter("#/").endsWith("Card")) continue
            val value = e.getValue("value")
            val positive = e["valid"]?.jsonPrimitive?.booleanOrNull ?: (e["expect"]?.jsonPrimitive?.content == "accept")
            try {
                SurfaceCodec.decodeCard(value.toString())
                assertTrue("public fixture ${e["name"]} must reject", positive)
                accepted++
            } catch (error: SurfaceProtocolException) {
                assertFalse("public fixture ${e["name"]} rejected: ${error.message}", positive)
                rejected++
            }
        }
        assertTrue(accepted >= 7); assertTrue(rejected > 0)
    }
    @Test fun unsignedCoordinatesAndBudgetGuard() {
        assertEquals("8000000000000000", Hex64("7fffffffffffffff").next().value)
        assertTrue(Hex64("ffffffffffffffff") > Hex64("7fffffffffffffff"))
        assertThrows(SurfaceProtocolException::class.java) { Hex64("ffffffffffffffff").next() }
        assertThrows(SurfaceProtocolException::class.java) { StrictSurfaceJson.parse("{\"a\":1,\"\\u0061\":2}", 1024) }
        assertThrows(SurfaceProtocolException::class.java) { StrictSurfaceJson.parse("[\"\\ud800\"]", 1024) }
        assertThrows(SurfaceProtocolException::class.java) { StrictSurfaceJson.parse("[".repeat(66) + "0" + "]".repeat(66), 1024) }
    }
    @Test fun publishedWindowAndEventExamples() {
        var checked = 0
        for (e in examples("examples/fixtures.json")) {
            val schema = e["schema"]?.jsonPrimitive?.content ?: continue
            if (e["valid"]?.jsonPrimitive?.booleanOrNull != true) continue
            when {
                schema.endsWith("/WindowResponse") -> { SurfaceCodec.decodeWindow(e.getValue("value").toString()); checked++ }
                schema.endsWith("/WindowEvent") -> { SurfaceCodec.decodeEvent(e.getValue("value").toString()); checked++ }
            }
        }
        assertTrue(checked >= 2)
    }
}
