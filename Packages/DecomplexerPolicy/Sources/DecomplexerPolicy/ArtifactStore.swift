import CryptoKit
import Foundation

public enum ArtifactStoreError: Error, Equatable {
    case digestMismatch(expected: String, actual: String)
    case byteCountMismatch(expected: Int, actual: Int)
}

public actor ArtifactStore {
    private let directory: URL
    private let fileManager: FileManager

    public init(directory: URL, fileManager: FileManager = .default) {
        self.directory = directory
        self.fileManager = fileManager
    }

    public func installedURL(for artifact: PolicyManifest.Artifact) -> URL? {
        let candidate = destination(for: artifact.sha256)
        return fileManager.fileExists(atPath: candidate.path) ? candidate : nil
    }

    @discardableResult
    public func install(_ data: Data, artifact: PolicyManifest.Artifact) throws -> URL {
        guard data.count == artifact.byteCount else {
            throw ArtifactStoreError.byteCountMismatch(expected: artifact.byteCount, actual: data.count)
        }
        let actual = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
        guard actual.caseInsensitiveCompare(artifact.sha256) == .orderedSame else {
            throw ArtifactStoreError.digestMismatch(expected: artifact.sha256, actual: actual)
        }

        try fileManager.createDirectory(at: directory, withIntermediateDirectories: true)
        let destination = destination(for: artifact.sha256)
        if fileManager.fileExists(atPath: destination.path) {
            return destination
        }
        let temporary = directory.appendingPathComponent(".\(UUID().uuidString).partial")
        do {
            try data.write(to: temporary, options: [.atomic, .completeFileProtectionUnlessOpen])
            try fileManager.moveItem(at: temporary, to: destination)
            return destination
        } catch {
            try? fileManager.removeItem(at: temporary)
            throw error
        }
    }

    private func destination(for digest: String) -> URL {
        directory.appendingPathComponent("geodb-\(digest.lowercased()).json.gz")
    }
}
