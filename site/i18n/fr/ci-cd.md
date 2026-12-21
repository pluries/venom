---
translates: ci-cd
title: Utiliser venom dans des pipelines CI/CD
description: Comment exécuter venom dans un pipeline.
fingerprint: bc188979d8a80ca6b0e6bdf359e7d064b61169dbbd9b40a16c5bd7703adba768
drafted_by: claude
drafted_on: 2026-11-16
status: reviewed
reviewed_by: Christian Stephan
reviewed_on: 2026-12-21
reviewed_fingerprint: bc188979d8a80ca6b0e6bdf359e7d064b61169dbbd9b40a16c5bd7703adba768
---
# Utiliser venom dans des pipelines CI/CD {#use-venom-in-cicd-pipelines}

Venom peut être utilisé dans un environnement de développement ou sur votre serveur de CI.
Pour afficher correctement la sortie de venom, vous devrez probablement exporter la variable d'environnement `IS_TTY=true` avant de lancer venom.
