// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "DecomplexerPolicy",
    platforms: [.iOS(.v18), .macOS(.v15)],
    products: [.library(name: "DecomplexerPolicy", targets: ["DecomplexerPolicy"])],
    targets: [
        .target(name: "DecomplexerPolicy"),
        .testTarget(name: "DecomplexerPolicyTests", dependencies: ["DecomplexerPolicy"]),
    ]
)
