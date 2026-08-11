import Foundation

public struct PathObservation: Sendable, Equatable {
    public let pathID: String
    public let latencyMilliseconds: Double
    public let lossRatio: Double
    public let handshakeFailed: Bool

    public init(pathID: String, latencyMilliseconds: Double, lossRatio: Double, handshakeFailed: Bool) {
        self.pathID = pathID
        self.latencyMilliseconds = latencyMilliseconds
        self.lossRatio = min(max(lossRatio, 0), 1)
        self.handshakeFailed = handshakeFailed
    }
}

public struct PathSelection: Sendable, Equatable {
    public let pathID: String?
    public let scores: [String: Double]
    public let changed: Bool
}

public struct PathScorer: Sendable {
    public var alpha = 0.35
    public var lossPenaltyMilliseconds = 1_500.0
    public var failurePenaltyMilliseconds = 5_000.0
    public var switchMargin = 0.15
    public var minimumHoldSeconds: TimeInterval = 60

    private var latencyEWMA: [String: Double] = [:]
    private var lossEWMA: [String: Double] = [:]
    private var currentPathID: String?
    private var changedAt: Date?

    public init() {}

    public mutating func select(from observations: [PathObservation], now: Date = Date()) -> PathSelection {
        for observation in observations {
            latencyEWMA[observation.pathID] = ewma(
                previous: latencyEWMA[observation.pathID],
                sample: observation.latencyMilliseconds
            )
            lossEWMA[observation.pathID] = ewma(
                previous: lossEWMA[observation.pathID],
                sample: observation.lossRatio
            )
        }

        let scores = Dictionary(uniqueKeysWithValues: observations.map { observation in
            let score = (latencyEWMA[observation.pathID] ?? observation.latencyMilliseconds)
                + lossPenaltyMilliseconds * (lossEWMA[observation.pathID] ?? observation.lossRatio)
                + (observation.handshakeFailed ? failurePenaltyMilliseconds : 0)
            return (observation.pathID, score)
        })
        guard let best = scores.min(by: { $0.value < $1.value })?.key else {
            return PathSelection(pathID: currentPathID, scores: scores, changed: false)
        }

        let old = currentPathID
        if let current = currentPathID, let currentScore = scores[current], best != current {
            let heldFor = now.timeIntervalSince(changedAt ?? .distantPast)
            let materiallyBetter = (scores[best] ?? .infinity) < currentScore * (1 - switchMargin)
            if heldFor < minimumHoldSeconds || !materiallyBetter {
                return PathSelection(pathID: current, scores: scores, changed: false)
            }
        }

        currentPathID = best
        if old != best { changedAt = now }
        return PathSelection(pathID: best, scores: scores, changed: old != best)
    }

    private func ewma(previous: Double?, sample: Double) -> Double {
        guard let previous else { return sample }
        return alpha * sample + (1 - alpha) * previous
    }
}
