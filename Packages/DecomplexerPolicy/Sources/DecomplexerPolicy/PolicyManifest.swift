import CryptoKit
import Foundation

public struct SignedPolicyEnvelope: Codable, Sendable, Equatable {
    public let algorithm: String
    public let keyID: String
    public let payload: String
    public let signature: String

    public init(algorithm: String, keyID: String, payload: String, signature: String) {
        self.algorithm = algorithm
        self.keyID = keyID
        self.payload = payload
        self.signature = signature
    }
}

public struct PolicyManifest: Codable, Sendable, Equatable {
    public let schemaVersion: String
    public let version: String
    public let issuedAt: Date
    public let expiresAt: Date
    public let managementURL: URL
    public let geoDB: Artifact
    public let enterpriseCIDRs: [String]
    public let enterpriseDomains: [String]
    public let paths: [EgressPath]
    public let publicFailOpen: Bool

    public struct Artifact: Codable, Sendable, Equatable {
        public let url: URL
        public let sha256: String
        public let byteCount: Int
    }

    public struct EgressPath: Codable, Sendable, Equatable, Identifiable {
        public enum Kind: String, Codable, Sendable {
            case hysteria2
            case trojanTLS = "trojan-tls"
            case netbirdRelay = "netbird-relay"
        }

        public let id: String
        public let region: String
        public let kind: Kind
        public let endpoint: String
        public let serverName: String?
        public let credential: String?
        public let priority: Int
    }
}

public enum PolicyVerificationError: Error, Equatable {
    case unsupportedAlgorithm
    case unknownKey
    case malformedPayload
    case malformedSignature
    case invalidSignature
    case expired
    case notYetValid
}

public struct PolicyVerifier: Sendable {
    private let keys: [String: Curve25519.Signing.PublicKey]

    public init(rawPublicKeys: [String: Data]) throws {
        self.keys = try rawPublicKeys.mapValues(Curve25519.Signing.PublicKey.init(rawRepresentation:))
    }

    public func verify(
        _ envelope: SignedPolicyEnvelope,
        now: Date = Date(),
        clockSkew: TimeInterval = 300
    ) throws -> PolicyManifest {
        guard envelope.algorithm == "Ed25519" else {
            throw PolicyVerificationError.unsupportedAlgorithm
        }
        guard let key = keys[envelope.keyID] else {
            throw PolicyVerificationError.unknownKey
        }
        guard let payload = Data(base64Encoded: envelope.payload) else {
            throw PolicyVerificationError.malformedPayload
        }
        guard let signature = Data(base64Encoded: envelope.signature) else {
            throw PolicyVerificationError.malformedSignature
        }
        guard key.isValidSignature(signature, for: payload) else {
            throw PolicyVerificationError.invalidSignature
        }

        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        let manifest = try decoder.decode(PolicyManifest.self, from: payload)
        guard manifest.issuedAt <= now.addingTimeInterval(clockSkew) else {
            throw PolicyVerificationError.notYetValid
        }
        guard manifest.expiresAt >= now.addingTimeInterval(-clockSkew) else {
            throw PolicyVerificationError.expired
        }
        return manifest
    }
}
