import CryptoKit
import Foundation
import Testing
@testable import DecomplexerPolicy

@Test func verifiesSignedPolicyAndRejectsTampering() throws {
    let privateKey = Curve25519.Signing.PrivateKey()
    let payload = Data("""
    {"schemaVersion":"re8ch.mobile-policy/v1","version":"test-1","issuedAt":"2026-08-11T00:00:00Z","expiresAt":"2026-08-12T00:00:00Z","managementURL":"https://access.re8ch.com:8443","geoDB":{"url":"https://agent.re8ch.com:8443/v1/mobile/artifacts/abc","sha256":"abc","byteCount":3},"enterpriseCIDRs":["100.64.0.0/10"],"enterpriseDomains":["internal.re8ch.com"],"paths":[],"publicFailOpen":true}
    """.utf8)
    let signature = try privateKey.signature(for: payload)
    let envelope = SignedPolicyEnvelope(
        algorithm: "Ed25519",
        keyID: "test",
        payload: payload.base64EncodedString(),
        signature: signature.base64EncodedString()
    )
    let verifier = try PolicyVerifier(rawPublicKeys: ["test": privateKey.publicKey.rawRepresentation])
    let now = try #require(ISO8601DateFormatter().date(from: "2026-08-11T12:00:00Z"))
    #expect(try verifier.verify(envelope, now: now).version == "test-1")

    let tampered = SignedPolicyEnvelope(
        algorithm: envelope.algorithm,
        keyID: envelope.keyID,
        payload: Data("{}".utf8).base64EncodedString(),
        signature: envelope.signature
    )
    #expect(throws: PolicyVerificationError.invalidSignature) {
        try verifier.verify(tampered, now: now)
    }
}

@Test func rejectsExpiredPolicy() throws {
    let privateKey = Curve25519.Signing.PrivateKey()
    let payload = Data("""
    {"schemaVersion":"re8ch.mobile-policy/v1","version":"expired","issuedAt":"2026-08-01T00:00:00Z","expiresAt":"2026-08-02T00:00:00Z","managementURL":"https://access.re8ch.com:8443","geoDB":{"url":"https://example.invalid/db","sha256":"abc","byteCount":3},"enterpriseCIDRs":[],"enterpriseDomains":[],"paths":[],"publicFailOpen":true}
    """.utf8)
    let envelope = SignedPolicyEnvelope(
        algorithm: "Ed25519",
        keyID: "test",
        payload: payload.base64EncodedString(),
        signature: try privateKey.signature(for: payload).base64EncodedString()
    )
    let verifier = try PolicyVerifier(rawPublicKeys: ["test": privateKey.publicKey.rawRepresentation])
    #expect(throws: PolicyVerificationError.expired) {
        try verifier.verify(envelope, now: Date(timeIntervalSince1970: 1_800_000_000))
    }
}
