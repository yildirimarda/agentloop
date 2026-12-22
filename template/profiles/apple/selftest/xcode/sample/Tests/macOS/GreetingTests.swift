import XCTest
@testable import SampleMac

final class GreetingTests: XCTestCase {
    func testHello() { XCTAssertEqual(Greeting.hello("x"), "Hello x") }
}
