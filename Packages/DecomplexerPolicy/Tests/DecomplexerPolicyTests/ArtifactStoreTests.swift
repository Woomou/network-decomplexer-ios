import CryptoKit
import Foundation
import Testing
@testable import DecomplexerPolicy

@Test func installsVerifiedArtifactAtomically() async throws {
    let root = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
    defer { try? FileManager.default.removeItem(at: root) }
    let data = Data("geodb".utf8)
    let digest = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    let artifact = PolicyManifest.Artifact(
        url: try #require(URL(string: "https://agent.re8ch.com:8443/v1/mobile/artifacts/\(digest)")),
        sha256: digest,
        byteCount: data.count
    )
    let store = ArtifactStore(directory: root)
    let installed = try await store.install(data, artifact: artifact)
    #expect(try Data(contentsOf: installed) == data)
    #expect(await store.installedURL(for: artifact) == installed)
}

@Test func rejectsArtifactWithWrongDigest() async throws {
    let root = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
    defer { try? FileManager.default.removeItem(at: root) }
    let artifact = PolicyManifest.Artifact(
        url: try #require(URL(string: "https://example.invalid/geodb")),
        sha256: String(repeating: "0", count: 64),
        byteCount: 3
    )
    let store = ArtifactStore(directory: root)
    await #expect(throws: ArtifactStoreError.self) {
        try await store.install(Data("bad".utf8), artifact: artifact)
    }
}
