import XCTest

final class GreetingUITests: XCTestCase {
    @MainActor
    func testGreetingIsShown() {
        let app = XCUIApplication()
        app.launch()
        XCTAssertTrue(app.staticTexts["greeting"].waitForExistence(timeout: 30))
        // on macOS SwiftUI exposes a Text's string as the element's value (label is empty)
        XCTAssertEqual(app.staticTexts["greeting"].value as? String, "Hello agentloop")
    }
}
