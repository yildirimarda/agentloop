import XCTest
@testable import SampleiOS

final class GreetingTests: XCTestCase {
    func testHello() { XCTAssertEqual(Greeting.hello("x"), "Hello x") }
}
