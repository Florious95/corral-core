package dev.agentmirror.app.conversation.surface

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import dev.agentmirror.app.conversation.ConversationPalette
import dev.agentmirror.app.ui.theme.TermPalette
import kotlinx.serialization.json.*
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import java.io.File
import java.time.Instant

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class DeveloperSurfaceCardsTest {
    @get:Rule val compose = createComposeRule()
    private fun cards(): List<SurfaceCard> {
        fun examples(path: String) = Json.parseToJsonElement(listOf(File("server/docs/$path"), File("../server/docs/$path")).first { it.isFile }.readText()).jsonObject.getValue("fixtures").jsonArray
        return (examples("examples/fixtures.json") + examples("schemas/1.1/fixtures.json")).mapNotNull { e ->
            val o = e.jsonObject
            if (o["valid"]?.jsonPrimitive?.booleanOrNull != true && o["expect"]?.jsonPrimitive?.content != "accept") return@mapNotNull null
            val v = o["value"] as? JsonObject ?: return@mapNotNull null
            if (v["schema_version"] != JsonPrimitive(1) || v["card_id"] == null) return@mapNotNull null
            runCatching { SurfaceCodec.decodeCard(v.toString()) }.getOrNull()
        }.distinctBy { it.javaClass }
    }
    @Test fun sevenTypedCardsExposeStableSemanticRoots() {
        val cards = cards(); assertEquals(7, cards.size)
        var current by mutableStateOf(cards.first())
        compose.setContent { MaterialTheme { RichCard(current, ConversationPalette.of(TermPalette.of(true)), CardPresentation(expanded = true, openDiffFile = 0, openDiffHunk = 0), {}) } }
        cards.forEach { card ->
            compose.runOnIdle { current = card }
            compose.onNodeWithTag("surface-card-${card.header.cardId.value}").assertExists()
            compose.onNodeWithTag("surface-status-${card.header.cardId.value}").assertExists()
            compose.onNodeWithTag("surface-toggle-${card.header.cardId.value}").assertExists()
        }
    }
    @Test fun optionSelectionAndCancelAreOnlyExplicitUserIntents() {
        val card = cards().filterIsInstance<QuestionnaireCard>().first()
        val intents = mutableListOf<CardIntent>()
        val view = CardPresentation(expanded = true, editable = true, calibratedHostTime = Instant.parse(card.body.expiresAt).minusMillis(1))
        compose.setContent { MaterialTheme { RichCard(card, ConversationPalette.of(TermPalette.of(true)), view, { intents += it }) } }
        assertTrue(intents.isEmpty())
        val q = card.body.questions.first(); val option = q.options.first()
        compose.onNodeWithTag("surface-option-${q.questionId}-${option.optionId}").performClick()
        assertEquals(listOf(CardIntent.Select(q.questionId, option.optionId)), intents)
        compose.onNodeWithTag("surface-cancel-${card.header.cardId.value}").performClick()
        assertEquals(CardIntent.Cancel, intents.last())
        compose.onNodeWithText("此问卷仅支持列出的选项。需要补充文字？取消问卷后作为普通消息发送。").assertExists()
    }
    @Test fun approvalIsNotAutomaticAndReadonlyReallyDisablesDecision() {
        val card = cards().filterIsInstance<ApprovalDialog>().first()
        val intents = mutableListOf<CardIntent>()
        var view by mutableStateOf(CardPresentation(expanded = true))
        compose.setContent { MaterialTheme { RichCard(card, ConversationPalette.of(TermPalette.of(true)), view, { intents += it }) } }
        compose.onNodeWithTag("surface-allow-${card.header.cardId.value}").assertIsNotEnabled()
        assertTrue(intents.isEmpty())
        compose.runOnIdle { view = view.copy(editable = true, calibratedHostTime = Instant.parse(card.body.expiresAt).minusMillis(1)) }
        compose.onNodeWithTag("surface-deny-${card.header.cardId.value}").assertIsEnabled().performClick()
        assertEquals(listOf(CardIntent.Deny), intents)
    }
}
