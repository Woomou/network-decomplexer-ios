import Foundation
import Testing
@testable import DecomplexerPolicy

@Test func holdsCurrentPathUntilMarginAndHoldAreSatisfied() {
    var scorer = PathScorer()
    let start = Date(timeIntervalSince1970: 1_700_000_000)
    let initial = scorer.select(from: [
        .init(pathID: "la-hy2", latencyMilliseconds: 100, lossRatio: 0, handshakeFailed: false),
        .init(pathID: "kl-hy2", latencyMilliseconds: 140, lossRatio: 0, handshakeFailed: false),
    ], now: start)
    #expect(initial.pathID == "la-hy2")

    let early = scorer.select(from: [
        .init(pathID: "la-hy2", latencyMilliseconds: 500, lossRatio: 0.5, handshakeFailed: false),
        .init(pathID: "kl-hy2", latencyMilliseconds: 60, lossRatio: 0, handshakeFailed: false),
    ], now: start.addingTimeInterval(20))
    #expect(early.pathID == "la-hy2")

    let switched = scorer.select(from: [
        .init(pathID: "la-hy2", latencyMilliseconds: 500, lossRatio: 0.5, handshakeFailed: true),
        .init(pathID: "kl-hy2", latencyMilliseconds: 60, lossRatio: 0, handshakeFailed: false),
    ], now: start.addingTimeInterval(61))
    #expect(switched.pathID == "kl-hy2")
    #expect(switched.changed)
}
