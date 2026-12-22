import XCTest

final class GreetingUITests: XCTestCase {
    @MainActor
    func testGreetingIsShown() {
        let app = XCUIApplication()
        app.launch()
        XCTAssertTrue(app.staticTexts["greeting"].waitForExistence(timeout: 30))
        XCTAssertEqual(app.staticTexts["greeting"].label, "Hello agentloop")
    }
}
