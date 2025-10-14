import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test

class KataTest {
    private lateinit var fixture: Kata

    @BeforeEach
    fun setUp() {
        fixture = Kata()
    }

    @Test
    fun `hello should return message with specified name`() {
        val name = "Ingage"
        assertEquals("Hello $name", fixture.hello(name))
    }
    
    @Test
    fun `small map shortest path should be correct`() {
        val smallMap = fixture.loadMap("../../cornfield-small.txt")
        val smallPath = fixture.findShortestPath(smallMap)
        
        val expected = listOf(
            Pair(1, 0), Pair(1, 1), Pair(1, 2), Pair(1, 3),
            Pair(1, 4), Pair(1, 5), Pair(1, 6), Pair(1, 7),
            Pair(2, 7), Pair(3, 7), Pair(3, 8), Pair(4, 8),
            Pair(5, 8), Pair(6, 8), Pair(7, 8), Pair(8, 8),
            Pair(8, 9)
        )
        
        assertEquals(expected, smallPath)
    }
    
    @Test
    fun `large map shortest path should be correct`() {
        val largeMap = fixture.loadMap("../../cornfield-large.txt")
        val largePath = fixture.findShortestPath(largeMap)
        
        val expected = listOf(
            Pair(13, 0), Pair(13, 1), Pair(14, 1), Pair(15, 1),
            Pair(15, 2), Pair(15, 3), Pair(16, 3), Pair(17, 3),
            Pair(17, 2), Pair(17, 1), Pair(18, 1), Pair(19, 1),
            Pair(20, 1), Pair(21, 1), Pair(22, 1), Pair(23, 1),
            Pair(24, 1), Pair(25, 1), Pair(25, 2), Pair(25, 3),
            Pair(25, 4), Pair(25, 5), Pair(25, 6), Pair(25, 7),
            Pair(25, 8), Pair(25, 9), Pair(25, 10), Pair(25, 11),
            Pair(25, 12), Pair(25, 13), Pair(26, 13), Pair(27, 13),
            Pair(28, 13), Pair(29, 13), Pair(29, 12), Pair(29, 11),
            Pair(28, 11), Pair(27, 11), Pair(27, 10), Pair(27, 9),
            Pair(27, 8), Pair(27, 7), Pair(27, 6), Pair(27, 5),
            Pair(27, 4), Pair(27, 3), Pair(27, 2), Pair(27, 1),
            Pair(28, 1), Pair(29, 1), Pair(30, 1), Pair(31, 1),
            Pair(31, 2), Pair(31, 3), Pair(30, 3), Pair(29, 3),
            Pair(29, 4), Pair(29, 5), Pair(29, 6), Pair(29, 7),
            Pair(29, 8), Pair(29, 9), Pair(30, 9), Pair(31, 9),
            Pair(31, 10), Pair(31, 11), Pair(31, 12), Pair(31, 13),
            Pair(31, 14), Pair(31, 15), Pair(31, 16), Pair(31, 17),
            Pair(31, 18), Pair(31, 19), Pair(31, 20), Pair(31, 21),
            Pair(31, 22), Pair(31, 23), Pair(30, 23), Pair(29, 23),
            Pair(29, 24), Pair(29, 25), Pair(29, 26), Pair(29, 27),
            Pair(29, 28), Pair(29, 29), Pair(30, 29), Pair(31, 29),
            Pair(31, 30), Pair(31, 31), Pair(31, 32)
        )
        
        assertEquals(expected, largePath)
    }
}
